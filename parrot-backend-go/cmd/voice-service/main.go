package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/event"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/otel"
	"parrot-backend-go/internal/voice_svc"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	"github.com/kitex-contrib/obs-opentelemetry/tracing"
	registryetcd "github.com/kitex-contrib/registry-etcd"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// voice-service 独立微服务入口
// 阶段 2.3：声音克隆服务，独占 voices 表
func main() {
	cfg := config.Load()

	// 阶段 3.2：初始化 OpenTelemetry TracerProvider（OTLP HTTP → Jaeger）
	tp, err := otel.InitTracer("parrot-voice", cfg.JaegerEndpoint)
	if err != nil {
		log.Printf("[otel] TracerProvider 初始化失败（链路追踪不可用）: %v", err)
	}
	defer otel.Shutdown(tp)

	db := initDB(cfg)
	aiClient := ai.New(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIDefaultModel)

	eventBus := event.NewBus(cfg.RedisURL)
	defer eventBus.Close()
	outboxPublisher := event.NewOutboxPublisher(db, eventBus)
	outboxPublisher.Start()
	defer outboxPublisher.Stop()

	impl := voice_svc.NewImpl(db, aiClient)

	addr := ":" + getEnv("VOICE_SERVICE_PORT", "8889")
	_, port, _ := net.SplitHostPort(addr)

	opts := []server.Option{
		server.WithServiceAddr(&net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: parsePort(port)}),
		server.WithSuite(tracing.NewServerSuite()),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: "parrot.voice"}),
	}
	if cfg.EtcdAddr != "" {
		r, err := registryetcd.NewEtcdRegistry([]string{cfg.EtcdAddr})
		if err != nil {
			log.Fatalf("etcd 注册中心初始化失败: %v", err)
		}
		opts = append(opts, server.WithRegistry(r))
		log.Printf("[voice-service] 注册到 etcd (%s)", cfg.EtcdAddr)
	} else {
		log.Printf("[voice-service] 直连模式，未启用 etcd 注册")
	}

	svr := voiceservice.NewServer(impl, opts...)

	go func() {
		log.Printf("[voice-service] 启动，监听 %s", addr)
		if err := svr.Run(); err != nil {
			log.Fatalf("[voice-service] 启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[voice-service] 服务关闭中...")
	svr.Stop()
}

func initDB(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.PGDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("[voice-service] PostgreSQL 连接失败: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(15)
	sqlDB.SetMaxIdleConns(5)
	if err := db.AutoMigrate(&model.Voice{}, &model.EventOutbox{}); err != nil {
		log.Fatalf("[voice-service] 表迁移失败: %v", err)
	}
	log.Println("[voice-service] PostgreSQL 连接成功")
	return db
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parsePort(s string) int {
	p := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			p = p*10 + int(c-'0')
		}
	}
	if p == 0 {
		p = 8889
	}
	return p
}
