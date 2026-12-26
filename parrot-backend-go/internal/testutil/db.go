package testutil

import (
	"testing"

	"parrot-backend-go/internal/cache"
	"parrot-backend-go/internal/database"
	"parrot-backend-go/internal/model"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenDB 打开内存 SQLite 并迁移全部模型
func OpenDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := database.DeduplicateInteractions(db); err != nil {
		t.Fatalf("dedupe: %v", err)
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
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// OpenRedis 启动 miniredis 并返回 cache + URL
func OpenRedis(t *testing.T) (*cache.Cache, string, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	url := "redis://" + mr.Addr()
	return cache.New(url), url, mr
}

// OpenPostgresIfAvailable 在本地 PG 可用时打开，否则 skip
func OpenPostgresIfAvailable(t *testing.T) *gorm.DB {
	t.Helper()
	cfgDSN := "host=localhost port=5432 user=parrot password=Parrot123 dbname=parrot sslmode=disable"
	db, err := gorm.Open(postgresDialector(cfgDSN), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skip("postgres unavailable")
	}
	sqlDB, err := db.DB()
	if err != nil || sqlDB.Ping() != nil {
		t.Skip("postgres unavailable")
	}
	_ = database.MigrateAll(db)
	return db
}
