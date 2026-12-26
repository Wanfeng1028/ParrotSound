package main

import (
	"context"
	"log"
	"os"
	"time"

	"parrot-backend-go/internal/admin"
	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/auth"
	"parrot-backend-go/internal/cache"
	"parrot-backend-go/internal/community"
	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/database"
	"parrot-backend-go/internal/dubbing"
	"parrot-backend-go/internal/event"
	"parrot-backend-go/internal/help"
	"parrot-backend-go/internal/otel"
	"parrot-backend-go/internal/router"
	"parrot-backend-go/internal/system"
	"parrot-backend-go/internal/task"
	"parrot-backend-go/internal/teaching"
	"parrot-backend-go/internal/user"
	"parrot-backend-go/internal/voice"
	"parrot-backend-go/kitex_gen/dubbing/dubbingservice"
	"parrot-backend-go/kitex_gen/user/userservice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/fallback"
	"github.com/cloudwego/kitex/pkg/utils"
	"github.com/kitex-contrib/obs-opentelemetry/tracing"
	registryetcd "github.com/kitex-contrib/registry-etcd"
)

func main() {
	cfg := config.Load()

	tp, err := otel.InitTracer("parrot-gateway", cfg.JaegerEndpoint)
	if err != nil {
		log.Printf("[otel] TracerProvider 初始化失败（链路追踪不可用）: %v", err)
	}
	defer otel.Shutdown(tp)

	db := database.InitPostgres(cfg)
	redisCache := cache.New(cfg.RedisURL)
	aiClient := ai.New(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIDefaultModel)

	taskQueue := task.NewQueue(db, cfg.RedisURL)
	defer taskQueue.Close()
	taskHandlers := task.NewHandlers(taskQueue, aiClient, db)
	task.StartWorkerWithOptions(cfg.RedisURL, cfg.QueueConcurrency, taskHandlers, task.TeachingWorkerOptions())
	reaper := task.NewReaper(db, task.DefaultTimeouts())
	reaper.Start()

	eventBus := event.NewBus(cfg.RedisURL)
	defer eventBus.Close()
	outboxPublisher := event.NewOutboxPublisher(db, eventBus)
	outboxPublisher.Start()
	defer outboxPublisher.Stop()

	dubbingClient := newKitexClient("parrot.dubbing", "DUBBING_SERVICE_ADDR", "127.0.0.1:8888", cfg).(dubbingservice.Client)
	voiceClient := newKitexClient("parrot.voice", "VOICE_SERVICE_ADDR", "127.0.0.1:8889", cfg).(voiceservice.Client)
	userClient := newKitexClient("parrot.user", "USER_SERVICE_ADDR", "127.0.0.1:8890", cfg).(userservice.Client)

	authHandler := auth.NewHandler(userClient)
	dubbingHandler := dubbing.NewHandler(dubbingClient)
	taskHandler := task.NewTaskHandler(taskQueue)
	voiceHandler := voice.NewHandler(voiceClient, userClient, cfg)
	teachingHandler := teaching.NewHandler(db, taskQueue, cfg)
	communityHandler := community.NewHandler(voiceClient, userClient)
	helpHandler := help.NewHandler(db)
	userHandler := user.NewHandler(db, userClient, voiceClient, cfg)
	adminHandler := admin.NewHandler(db, cfg, voiceClient, userClient)
	systemHandler := system.NewHandler(cfg)

	deps := &router.Dependencies{
		DB: db, Cache: redisCache, Cfg: cfg,
		Auth: authHandler, Dubbing: dubbingHandler, Task: taskHandler,
		Voice: voiceHandler, Teaching: teachingHandler,
		Community: communityHandler, Help: helpHandler,
		User: userHandler, Admin: adminHandler, System: systemHandler,
	}
	h := server.Default(server.WithHostPorts(":" + cfg.Port))
	h.Use(otel.HTTPMiddleware())
	router.Setup(deps, h)

	log.Printf("[gateway] Hertz 网关启动，监听 :%s", cfg.Port)
	h.Spin()
}

func newKitexClient(serviceName, envKey, defaultAddr string, cfg *config.Config) interface{} {
	opts := []client.Option{
		client.WithRPCTimeout(10 * time.Second),
		client.WithConnectTimeout(3 * time.Second),
		client.WithSuite(tracing.NewClientSuite()),
		client.WithCircuitBreaker(circuitbreak.NewCBSuite(circuitbreak.RPCInfo2Key)),
		client.WithFallback(fallback.TimeoutAndCBFallback(func(ctx context.Context, _ utils.KitexArgs, _ utils.KitexResult, err error) error {
			log.Printf("[rpc][fallback] %s 降级: %v", serviceName, err)
			return err
		})),
	}

	if cfg.EtcdAddr != "" {
		r, err := registryetcd.NewEtcdResolver([]string{cfg.EtcdAddr})
		if err != nil {
			log.Fatalf("etcd resolver 初始化失败: %v", err)
		}
		opts = append(opts, client.WithResolver(r))
		log.Printf("%s 客户端：etcd 服务发现 (%s)", serviceName, cfg.EtcdAddr)
	} else {
		addr := os.Getenv(envKey)
		if addr == "" {
			addr = defaultAddr
		}
		opts = append(opts, client.WithHostPorts(addr))
		log.Printf("%s 客户端：直连模式 (%s)", serviceName, addr)
	}

	switch serviceName {
	case "parrot.dubbing":
		cli, err := dubbingservice.NewClient(serviceName, opts...)
		if err != nil {
			log.Fatalf("%s 客户端创建失败: %v", serviceName, err)
		}
		return cli
	case "parrot.voice":
		cli, err := voiceservice.NewClient(serviceName, opts...)
		if err != nil {
			log.Fatalf("%s 客户端创建失败: %v", serviceName, err)
		}
		return cli
	case "parrot.user":
		cli, err := userservice.NewClient(serviceName, opts...)
		if err != nil {
			log.Fatalf("%s 客户端创建失败: %v", serviceName, err)
		}
		return cli
	}
	log.Fatalf("未知服务: %s", serviceName)
	return nil
}
