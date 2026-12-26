package database

import (
	"crypto/rand"
	"encoding/hex"
	"log"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func randomPassword() string {
	buf := make([]byte, 9)
	if _, err := rand.Read(buf); err != nil {
		return hex.EncodeToString([]byte("fallback-local"))
	}
	return hex.EncodeToString(buf)
}

// InitPostgres 初始化 PostgreSQL 连接并自动迁移表结构
func InitPostgres(cfg *config.Config) *gorm.DB {
	db, err := Open(cfg)
	if err != nil {
		log.Fatalf("PostgreSQL 连接失败: %v", err)
	}
	if err := MigrateAll(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	Seed(db, cfg)
	log.Println("PostgreSQL 连接成功，表结构已迁移")
	return db
}

// Open 打开 PostgreSQL 连接（不迁移）
func Open(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.PGDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	return db, nil
}

// MigrateAll 迁移全部业务表并创建索引
func MigrateAll(db *gorm.DB) error {
	if db.Dialector.Name() == "postgres" {
		_ = db.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm").Error
	}
	if err := DeduplicateInteractions(db); err != nil {
		return err
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Task{},
		&model.Job{},
		&model.Voice{},
		&model.Notification{},
		&model.TeachingProject{},
		&model.Interaction{},
		&model.Feedback{},
		&model.Tutorial{},
		&model.Admin{},
		&model.EventOutbox{},
	); err != nil {
		return err
	}
	ensureIndexes(db)
	return nil
}

func ensureIndexes(db *gorm.DB) {
	if db.Dialector.Name() != "postgres" {
		return
	}
	stmts := []string{
		"CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)",
		"CREATE INDEX IF NOT EXISTS idx_voice_models_user ON voices(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_jobs_user_type ON jobs(user_id, type)",
		"CREATE INDEX IF NOT EXISTS idx_teaching_projects_user ON teaching_projects(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_user ON tasks(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_type_status_updated ON tasks(type, status, updated_at)",
		"CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read)",
		"CREATE INDEX IF NOT EXISTS idx_feedbacks_user ON feedbacks(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_event_outbox_status ON event_outbox(status)",
		"CREATE INDEX IF NOT EXISTS idx_voices_name_trgm ON voices USING GIN (name gin_trgm_ops)",
		"CREATE INDEX IF NOT EXISTS idx_voices_desc_trgm ON voices USING GIN (description gin_trgm_ops)",
		"CREATE INDEX IF NOT EXISTS idx_jobs_title_trgm ON jobs USING GIN (title gin_trgm_ops)",
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			log.Printf("[db] 索引创建跳过: %v", err)
		}
	}
}

// Seed 写入演示数据（幂等）
func Seed(db *gorm.DB, cfg *config.Config) {
	seedUsers(db, cfg)
	seedVoices(db)
	seedAdmin(db, cfg)
	seedTutorials(db)
	seedNotifications(db)
}

func seedUsers(db *gorm.DB, cfg *config.Config) {
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		return
	}
	password := ""
	if cfg != nil {
		password = cfg.DemoPassword
	}
	if password == "" {
		password = randomPassword()
		log.Printf("已生成演示用户密码（请立即写入本地 .env 的 DEMO_PASSWORD）: %s", password)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
	users := []model.User{
		{Email: "demo@parrot.local", Username: "Demo Creator", PasswordHash: string(hash), Phone: "13800000000", Age: "26", Gender: "女", Role: "user", Status: "active"},
		{Email: "community@parrot.local", Username: "Community Muse", PasswordHash: string(hash), Gender: "男", Role: "user", Status: "active"},
		{Email: "teacher@parrot.local", Username: "Course Builder", PasswordHash: string(hash), Gender: "女", Role: "user", Status: "active"},
	}
	db.Create(&users)
	log.Printf("已插入 %d 条演示用户", len(users))
}

func seedVoices(db *gorm.DB) {
	var count int64
	db.Model(&model.Voice{}).Count(&count)
	if count > 0 {
		return
	}

	voices := []model.Voice{
		{UserID: 1, Name: "超文男声", Tag: "男声 · 沉稳", Visibility: "public", Language: "cn", SampleAudioURL: "/api/media/voice-chaowen", Description: "基于公开中文样音，适合演示讲解与信息播报。", PlayCount: 123, LikeCount: 27, FavoriteCount: 12, UseCount: 18},
		{UserID: 1, Name: "小雅女声", Tag: "女声 · 温柔", Visibility: "public", Language: "cn", SampleAudioURL: "/api/media/voice-xiaoya", Description: "基于公开中文样音，适合课程解说、品牌旁白与温和表达。", PlayCount: 431, LikeCount: 55, FavoriteCount: 22, UseCount: 49},
	}
	db.Create(&voices)
	log.Printf("已插入 %d 条测试音色数据", len(voices))
}

func seedAdmin(db *gorm.DB, cfg *config.Config) {
	var count int64
	db.Model(&model.Admin{}).Count(&count)
	if count > 0 {
		return
	}

	username := "admin"
	password := ""
	if cfg != nil {
		if cfg.AdminUsername != "" {
			username = cfg.AdminUsername
		}
		password = cfg.AdminPassword
	}
	if password == "" {
		password = randomPassword()
		log.Printf("已生成管理员密码（请立即写入本地 .env 的 ADMIN_PASSWORD）: %s", password)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
	admin := &model.Admin{
		Username:     username,
		PasswordHash: string(hash),
		Gender:       "未设置",
		Status:       "active",
	}
	db.Create(admin)
	log.Printf("已创建默认管理员: %s", username)
}

func seedTutorials(db *gorm.DB) {
	var count int64
	db.Model(&model.Tutorial{}).Count(&count)
	if count > 0 {
		return
	}

	tutorials := []model.Tutorial{
		{Category: "guide", Title: "平台快速开始", Duration: "02:18", Summary: "了解项目结构与核心流程。", Content: "欢迎使用鹦音坊。登录后即可体验智能配音、声音克隆与教学创作。"},
		{Category: "dubbing", Title: "智能配音工作流", Duration: "03:12", Summary: "从 AI 文案生成到导出音频。", Content: "选择音色与模型，生成文稿，试听确认后即可导出音频记录。"},
		{Category: "clone", Title: "声音克隆最佳实践", Duration: "02:50", Summary: "上传样本、建模与社区发布。", Content: "上传清晰样本并填写描述，创建完成后可将音色公开到社区。"},
		{Category: "education", Title: "教学项目创建", Duration: "04:05", Summary: "生成讲解稿并创建教学任务。", Content: "保存教学项目后，可生成 AI 讲解稿并提交异步生成任务。"},
	}
	db.Create(&tutorials)
	log.Printf("已插入 %d 条教程数据", len(tutorials))
}

func seedNotifications(db *gorm.DB) {
	var count int64
	db.Model(&model.Notification{}).Count(&count)
	if count > 0 {
		return
	}
	items := []model.Notification{
		{UserID: 1, Type: "system", Title: "欢迎使用 ParrotSound", Desc: "登录后可体验智能配音、声音克隆与教学创作。"},
		{UserID: 1, Type: "info", Title: "声音克隆功能已启用", Desc: "上传样本后即可创建个人声音模型。"},
		{UserID: 1, Type: "system", Title: "教学项目模板已准备就绪", Desc: "可直接在教育教学页生成 AI 讲解稿。"},
	}
	db.Create(&items)
}
