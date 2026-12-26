package event

import (
	"testing"
	"time"

	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
)

func TestOutboxPublishAndIdempotentConsume(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	bus := NewBus(redisURL)
	defer bus.Close()

	if err := AppendToOutbox(db, EventDubbingExportDone, DubbingExportDoneEvent{UserID: 1, JobID: 2, Title: "demo"}); err != nil {
		t.Fatal(err)
	}

	pub := NewOutboxPublisher(db, bus)
	pub.publishPending()

	var row model.EventOutbox
	if err := db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.Status != "published" {
		t.Fatalf("status %s", row.Status)
	}

	handlers := NewEventHandlers(db)
	worker := StartEventWorker(redisURL, handlers)
	defer worker.Shutdown()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var count int64
		db.Model(&model.Notification{}).Count(&count)
		if count == 1 {
			n := &model.Notification{UserID: 1, Type: "info", Title: "音频导出完成", Desc: "x", EventID: model.EventIDPtr("dup-1")}
			if err := handlers.createNotification(n); err != nil {
				t.Fatal(err)
			}
			if err := handlers.createNotification(&model.Notification{UserID: 1, Type: "info", Title: "音频导出完成", Desc: "x", EventID: model.EventIDPtr("dup-1")}); err != nil {
				t.Fatal(err)
			}
			db.Model(&model.Notification{}).Where("event_id = ?", "dup-1").Count(&count)
			if count != 1 {
				t.Fatalf("idempotent consume failed: %d", count)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("event was not consumed")
}
