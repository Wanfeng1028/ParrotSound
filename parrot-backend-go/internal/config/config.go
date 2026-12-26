package config

import (
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config 全局配置，通过环境变量加载，启动时校验必填项
type Config struct {
	Port             string `envconfig:"PORT" default:"3000"`
	FrontendOrigin   string `envconfig:"FRONTEND_ORIGIN" default:"http://localhost:5173"`
	JWTSecret        string `envconfig:"JWT_SECRET" required:"true"`
	UploadDir        string `envconfig:"UPLOAD_DIR" default:"./uploads"`
	RequestLogSlowMs int    `envconfig:"REQUEST_LOG_SLOW_MS" default:"500"`
	CacheTTLSeconds  int    `envconfig:"CACHE_TTL_SECONDS" default:"300"`
	QueueConcurrency int    `envconfig:"QUEUE_CONCURRENCY" default:"10"`
	RedisURL         string `envconfig:"REDIS_URL" required:"true"`

	// PostgreSQL
	PGHost     string `envconfig:"PG_HOST" required:"true"`
	PGPort     int    `envconfig:"PG_PORT" default:"5432"`
	PGUser     string `envconfig:"PG_USER" required:"true"`
	PGPassword string `envconfig:"PG_PASSWORD" required:"true"`
	PGDatabase string `envconfig:"PG_DATABASE" required:"true"`
	PGSSLMode  string `envconfig:"PG_SSLMODE" default:"disable"`

	// AI Provider（OpenAI 兼容）。API Key 为空时走本地 mock，保证无密钥也能跑通业务闭环。
	AIProvider     string   `envconfig:"AI_PROVIDER" default:"openai-compatible"`
	AIBaseURL      string   `envconfig:"AI_BASE_URL" default:"https://api.openai.com/v1"`
	AIAPIKey       string   `envconfig:"AI_API_KEY"`
	AIDefaultModel string   `envconfig:"AI_DEFAULT_MODEL" default:"gpt-4o-mini"`
	AIModels       []string `envconfig:"AI_MODELS" default:"gpt-4o-mini,gpt-4.1-mini"`

	// SMTP：未配置 SMTP_HOST 时验证码进入开发模式（响应中返回 code）
	SMTPHost   string `envconfig:"SMTP_HOST"`
	SMTPPort   int    `envconfig:"SMTP_PORT" default:"587"`
	SMTPSecure bool   `envconfig:"SMTP_SECURE" default:"false"`
	SMTPUser   string `envconfig:"SMTP_USER"`
	SMTPPass   string `envconfig:"SMTP_PASS"`
	SMTPFrom   string `envconfig:"SMTP_FROM" default:"Parrot Sound <noreply@example.com>"`

	// 默认管理员 / 演示用户（首次启动种子）。密码留空时启动时随机生成并打印到日志。
	AdminUsername string `envconfig:"ADMIN_USERNAME" default:"admin"`
	AdminPassword string `envconfig:"ADMIN_PASSWORD"`
	DemoPassword  string `envconfig:"DEMO_PASSWORD"`

	// 阶段 2 微服务
	EtcdAddr string `envconfig:"ETCD_ADDR"`
	// 阶段 3 链路追踪
	JaegerEndpoint string `envconfig:"JAEGER_ENDPOINT" default:"localhost:4318"`
}

// PGDSN 返回 PostgreSQL 连接串
func (c *Config) PGDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Shanghai",
		c.PGHost, c.PGPort, c.PGUser, c.PGPassword, c.PGDatabase, c.PGSSLMode)
}

// RedisAddr 将 REDIS_URL 规范为 host:port，供 Asynq 使用。
// go-redis 接受 redis:// URL，但 Asynq RedisClientOpt.Addr 只接受 host:port。
func (c *Config) RedisAddr() string {
	return RedisAddr(c.RedisURL)
}

// RedisAddr 解析 Redis 地址。
func RedisAddr(redisURL string) string {
	redisURL = strings.TrimSpace(redisURL)
	if redisURL == "" {
		return "127.0.0.1:6379"
	}
	if strings.Contains(redisURL, "://") {
		u, err := url.Parse(redisURL)
		if err == nil && u.Host != "" {
			return u.Host
		}
	}
	return redisURL
}

// SMTPConfigured 是否已配置邮件发送
func (c *Config) SMTPConfigured() bool {
	return strings.TrimSpace(c.SMTPHost) != ""
}

// AIConfigured 是否已配置外部 AI
func (c *Config) AIConfigured() bool {
	return strings.TrimSpace(c.AIAPIKey) != ""
}

// Load 加载配置：先尝试 .env 文件，再从环境变量读取并校验
func Load() *Config {
	_ = godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}
	return &cfg
}
