package database

import (
	"testing"

	"parrot-backend-go/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestDeduplicateInteractionsBeforeUniqueIndex(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := DeduplicateInteractions(db); err != nil {
		t.Fatalf("missing table should be a no-op: %v", err)
	}

	if err := db.AutoMigrate(&model.Interaction{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrator().DropIndex(&model.Interaction{}, "uk_interaction"); err != nil {
		t.Fatal(err)
	}

	rows := []model.Interaction{
		{UserID: 1, ActorID: 2, VoiceID: 3, Type: "like"},
		{UserID: 1, ActorID: 2, VoiceID: 3, Type: "like"},
		{UserID: 1, ActorID: 2, VoiceID: 3, Type: "favorite"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}

	if err := DeduplicateInteractions(db); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&model.Interaction{}).Count(&count)
	if count != 2 {
		t.Fatalf("expected 2 rows after dedupe, got %d", count)
	}
	if err := db.AutoMigrate(&model.Interaction{}); err != nil {
		t.Fatalf("automigrate after dedupe: %v", err)
	}
}
