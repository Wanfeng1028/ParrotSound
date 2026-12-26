package task

import (
	"context"
	"testing"
	"time"

	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
)

func TestQueueCreateClaimComplete(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := NewQueue(db, redisURL)
	defer q.Close()

	id, err := q.CreateTask(TypeDubbingDraft, 1, DubbingDraftPayload{UserID: 1, Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if !q.claimTask(id) {
		t.Fatal("claim failed")
	}
	if !q.claimTask(id) {
		t.Fatal("running retry should be allowed")
	}
	q.markCompleted(id, map[string]string{"content": "ok"})
	got, err := q.GetTask(id, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "completed" || got.Progress != 100 {
		t.Fatalf("%+v", got)
	}
}

func TestDraftHandlerWithWorker(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := NewQueue(db, redisURL)
	defer q.Close()
	h := NewHandlers(q, ai.New("http://example.invalid", "", "gpt"), db)
	srv := StartWorkerWithOptions(redisURL, 2, h, DubbingWorkerOptions())
	defer srv.Shutdown()

	id, err := q.Submit(context.Background(), TypeDubbingDraft, 3, DubbingDraftPayload{UserID: 3, Prompt: "介绍产品"})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, err := q.GetTask(id, 3)
		if err == nil && got.Status == "completed" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	got, _ := q.GetTask(id, 3)
	t.Fatalf("task not completed: %+v", got)
}

func TestTeachingGenerateCreatesJobAndOutbox(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := NewQueue(db, redisURL)
	defer q.Close()
	h := NewHandlers(q, ai.New("http://example.invalid", "", "gpt"), db)
	srv := StartWorkerWithOptions(redisURL, 2, h, TeachingWorkerOptions())
	defer srv.Shutdown()

	id, err := q.Submit(context.Background(), TypeTeachingGenerate, 4, TeachingGeneratePayload{
		UserID: 4, Title: "第一课", Script: "大家好",
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, err := q.GetTask(id, 4)
		if err == nil && got.Status == "completed" {
			var jobs int64
			db.Model(&model.Job{}).Where("user_id = ? AND type = ?", 4, "teaching").Count(&jobs)
			if jobs != 1 {
				t.Fatalf("jobs %d", jobs)
			}
			var outbox int64
			db.Model(&model.EventOutbox{}).Count(&outbox)
			if outbox != 1 {
				t.Fatalf("outbox %d", outbox)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	got, _ := q.GetTask(id, 4)
	t.Fatalf("teaching task not completed: %+v", got)
}

func TestTeachingGenerateRejectsPrivateVoiceOfAnotherUser(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := NewQueue(db, redisURL)
	defer q.Close()
	h := NewHandlers(q, ai.New("http://example.invalid", "", "gpt"), db)
	srv := StartWorkerWithOptions(redisURL, 2, h, TeachingWorkerOptions())
	defer srv.Shutdown()

	private := model.Voice{UserID: 99, Name: "别人的私有音色", Visibility: "private", SampleAudioURL: "/uploads/secret.wav"}
	if err := db.Create(&private).Error; err != nil {
		t.Fatal(err)
	}
	voiceID := private.ID
	id, err := q.Submit(context.Background(), TypeTeachingGenerate, 4, TeachingGeneratePayload{
		UserID: 4, Title: "越权课件", Script: "大家好", VoiceID: &voiceID,
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, err := q.GetTask(id, 4)
		if err == nil && got.Status == "failed" {
			var jobs int64
			db.Model(&model.Job{}).Where("user_id = ?", 4).Count(&jobs)
			if jobs != 0 {
				t.Fatalf("private voice leaked into jobs: %d", jobs)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	got, _ := q.GetTask(id, 4)
	t.Fatalf("expected failed task, got %+v", got)
}

func TestReaperMarksTimedOutRunningTasks(t *testing.T) {
	db := testutil.OpenDB(t)
	task := model.Task{ID: "t-reap", Type: TypeDubbingDraft, UserID: 1, Status: "running", Progress: 15}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	db.Model(&model.Task{}).Where("id = ?", task.ID).Update("updated_at", time.Now().Add(-10*time.Minute))

	r := NewReaper(db, map[string]time.Duration{TypeDubbingDraft: time.Minute})
	r.scan()

	var got model.Task
	db.First(&got, "id = ?", task.ID)
	if got.Status != "failed" {
		t.Fatalf("expected failed, got %s", got.Status)
	}
}

func TestQueueForType(t *testing.T) {
	if QueueForType(TypeDubbingExport) != QueueDubbing {
		t.Fatal("dubbing queue")
	}
	if QueueForType(TypeTeachingGenerate) != QueueTeaching {
		t.Fatal("teaching queue")
	}
}
