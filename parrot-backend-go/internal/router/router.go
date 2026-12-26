package router

import (
	"context"
	"log"
	"os"
	"time"

	"parrot-backend-go/internal/admin"
	"parrot-backend-go/internal/auth"
	"parrot-backend-go/internal/cache"
	"parrot-backend-go/internal/community"
	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/dubbing"
	"parrot-backend-go/internal/help"
	"parrot-backend-go/internal/middleware"
	"parrot-backend-go/internal/system"
	"parrot-backend-go/internal/task"
	"parrot-backend-go/internal/teaching"
	"parrot-backend-go/internal/user"
	"parrot-backend-go/internal/voice"
	"parrot-backend-go/pkg/response"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/middlewares/server/recovery"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/hertz-contrib/cors"
	"github.com/hertz-contrib/gzip"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

type Dependencies struct {
	DB        *gorm.DB
	Cache     *cache.Cache
	Cfg       *config.Config
	Auth      *auth.Handler
	Dubbing   *dubbing.Handler
	Task      *task.TaskHandler
	Voice     *voice.Handler
	Teaching  *teaching.Handler
	Community *community.Handler
	Help      *help.Handler
	User      *user.Handler
	Admin     *admin.Handler
	System    *system.Handler
}

// Setup 构建 Hertz 路由（阶段 3.1：Gin → Hertz）
func Setup(deps *Dependencies, h *server.Hertz) {
	h.Use(recovery.Recovery())
	h.Use(gzip.Gzip(gzip.DefaultCompression))
	h.Use(cors.New(cors.Config{
		AllowOrigins:     []string{deps.Cfg.FrontendOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	h.Use(requestLogger(deps.Cfg.RequestLogSlowMs))

	uploadDir := deps.Cfg.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	_ = os.MkdirAll(uploadDir, 0o755)
	h.Static("/uploads", uploadDir)
	h.Use(uploadsCacheHeader())

	authLimiter := middleware.NewRateLimiter(rate.Every(15*time.Second), 20)
	codeLimiter := middleware.NewRateLimiter(rate.Every(37*time.Second), 8)
	aiLimiter := middleware.NewRateLimiter(rate.Every(3*time.Second), 20)
	exportLimiter := middleware.NewRateLimiter(rate.Every(3*time.Second), 20)
	interactionLimiter := middleware.NewRateLimiter(rate.Every(time.Second), 60)
	feedbackLimiter := middleware.NewRateLimiter(rate.Every(30*time.Second), 10)

	jwtAuth := middleware.JWTAuth(deps.Cfg.JWTSecret)

	api := h.Group("/api")
	{
		api.GET("/health", func(ctx context.Context, c *app.RequestContext) {
			response.OK(c, map[string]interface{}{"status": "ok", "timestamp": time.Now().Unix()})
		})

		api.GET("/ping", deps.System.Ping)
		api.GET("/ai/models", deps.System.AIModels)
		api.GET("/media/demo-audio", deps.System.DemoAudio)
		api.GET("/media/voice-chaowen", deps.System.VoiceChaoWen)
		api.GET("/media/voice-xiaoya", deps.System.VoiceXiaoYa)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/send-code", codeLimiter.Middleware("auth-code"), deps.Auth.SendCode)
			authGroup.POST("/register", authLimiter.Middleware("auth"), deps.Auth.Register)
			authGroup.POST("/login", authLimiter.Middleware("auth"), deps.Auth.Login)
			authGroup.POST("/social-login", authLimiter.Middleware("auth"), deps.Auth.SocialLogin)
			authGroup.POST("/reset-password", authLimiter.Middleware("auth"), deps.Auth.ResetPassword)
		}

		api.GET("/voices/library", deps.Voice.Library)

		commPub := api.Group("/community")
		{
			commPub.GET("/voices", deps.Community.ListVoices)
			commPub.GET("/rankings", deps.Community.Rankings)
		}

		helpPub := api.Group("/help")
		{
			helpPub.GET("/tutorials", deps.Help.ListTutorials)
			helpPub.GET("/tutorials/:id", deps.Help.GetTutorial)
		}

		api.POST("/admin/login", authLimiter.Middleware("admin"), deps.Admin.Login)

		authed := api.Group("")
		authed.Use(jwtAuth)
		{
			authed.GET("/auth/me", deps.Auth.Me)

			dub := authed.Group("/dubbing")
			{
				dub.GET("/options", deps.Dubbing.GetOptions)
				dub.POST("/ai-generate", aiLimiter.Middleware("ai"), deps.Dubbing.AIGenerate)
				dub.POST("/preview", exportLimiter.Middleware("export"), deps.Dubbing.Preview)
				dub.POST("/export", exportLimiter.Middleware("export"), deps.Dubbing.Export)
				dub.GET("/records", deps.Dubbing.GetRecords)
				dub.DELETE("/records/:id", deps.Dubbing.DeleteRecord)
			}

			voiceGroup := authed.Group("/voices")
			{
				voiceGroup.GET("/my", deps.Voice.My)
				voiceGroup.POST("", deps.Voice.Create)
				voiceGroup.PATCH("/:id/visibility", deps.Voice.UpdateVisibility)
				voiceGroup.DELETE("/:id", deps.Voice.Delete)
				voiceGroup.POST("/describe-ai", aiLimiter.Middleware("ai"), deps.Voice.DescribeAI)
			}

			teachGroup := authed.Group("/teaching")
			{
				teachGroup.GET("/projects", deps.Teaching.ListProjects)
				teachGroup.POST("/projects", deps.Teaching.SaveProject)
				teachGroup.POST("/ai-script", aiLimiter.Middleware("ai"), deps.Teaching.AIScript)
				teachGroup.POST("/generate", exportLimiter.Middleware("export"), deps.Teaching.Generate)
			}

			commAuth := authed.Group("/community")
			{
				commAuth.POST("/voices/:id/like", interactionLimiter.Middleware("interaction"), deps.Community.Like)
				commAuth.POST("/voices/:id/play", interactionLimiter.Middleware("interaction"), deps.Community.Play)
				commAuth.POST("/voices/:id/favorite", interactionLimiter.Middleware("interaction"), deps.Community.Favorite)
				commAuth.POST("/voices/:id/use", interactionLimiter.Middleware("interaction"), deps.Community.Use)
			}

			authed.POST("/help/feedback", feedbackLimiter.Middleware("feedback"), deps.Help.SubmitFeedback)

			userGroup := authed.Group("/users")
			{
				userGroup.PUT("/profile", deps.User.UpdateProfile)
				userGroup.PUT("/password", deps.User.UpdatePassword)
				userGroup.GET("/history", deps.User.GetHistory)
				userGroup.GET("/interactions", deps.User.GetInteractions)
				userGroup.GET("/notifications", deps.User.GetNotifications)
				userGroup.POST("/notifications/:id/read", deps.User.ReadNotification)
			}

			authed.GET("/tasks/:taskId", deps.Task.GetTask)
		}

		adminGroup := api.Group("/admin")
		adminGroup.Use(deps.Admin.Auth())
		{
			adminGroup.GET("/profile", deps.Admin.Profile)
			adminGroup.PUT("/profile", deps.Admin.UpdateProfile)
			adminGroup.PUT("/password", deps.Admin.UpdatePassword)
			adminGroup.GET("/stats", deps.Admin.Stats)
			adminGroup.GET("/system", deps.Admin.System)

			adminGroup.GET("/users", deps.Admin.ListUsers)
			adminGroup.GET("/users/:id", deps.Admin.GetUser)
			adminGroup.PUT("/users/:id", deps.Admin.UpdateUser)
			adminGroup.DELETE("/users/:id", deps.Admin.DeleteUser)

			adminGroup.GET("/voices", deps.Admin.ListVoices)
			adminGroup.PUT("/voices/:id", deps.Admin.UpdateVoice)
			adminGroup.DELETE("/voices/:id", deps.Admin.DeleteVoice)

			adminGroup.GET("/jobs", deps.Admin.ListJobs)
			adminGroup.DELETE("/jobs/:id", deps.Admin.DeleteJob)

			adminGroup.GET("/feedbacks", deps.Admin.ListFeedbacks)
			adminGroup.DELETE("/feedbacks/:id", deps.Admin.DeleteFeedback)

			adminGroup.GET("/teaching", deps.Admin.ListTeaching)
			adminGroup.DELETE("/teaching/:id", deps.Admin.DeleteTeaching)

			adminGroup.POST("/notifications/broadcast", deps.Admin.Broadcast)
		}
	}
}

func requestLogger(slowMs int) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		start := time.Now()
		c.Next(ctx)
		latency := time.Since(start)
		userID, _ := c.Get("userID")
		log.Printf("[request] method=%s path=%s status=%d latency=%v userID=%v",
			c.Method(), c.URI().Path(), c.Response.StatusCode(), latency, userID)
		if latency > time.Duration(slowMs)*time.Millisecond {
			log.Printf("[WARN][SLOW] %s %s %d %v",
				c.Method(), c.URI().Path(), c.Response.StatusCode(), latency)
		}
	}
}

func uploadsCacheHeader() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		c.Next(ctx)
		path := string(c.URI().Path())
		if len(path) >= 8 && path[:8] == "/uploads" {
			c.Response.Header.Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
		}
	}
}
