package voice_svc

import (
	"context"
	"testing"

	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
	"parrot-backend-go/kitex_gen/voice"
)

func TestVoiceCRUDAndStats(t *testing.T) {
	db := testutil.OpenDB(t)
	svc := NewImpl(db, ai.New("http://example.invalid", "", "gpt"))
	ctx := context.Background()

	created, err := svc.Create(ctx, &voice.CreateVoiceReq{
		UserId: 9, Name: "测试音色", Description: "desc", Tag: "女声", Visibility: "public", Language: "cn",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.SampleAudioUrl == "" {
		t.Fatal("expected default sample url")
	}

	var outbox int64
	db.Model(&model.EventOutbox{}).Count(&outbox)
	if outbox != 1 {
		t.Fatalf("expected outbox row, got %d", outbox)
	}

	list, err := svc.ListByUser(ctx, 9)
	if err != nil || len(list) != 1 {
		t.Fatalf("list %v %d", err, len(list))
	}

	ok, err := svc.UpdateVisibility(ctx, &voice.UpdateVisibilityReq{Id: created.Id, UserId: 9, Visibility: "private"})
	if err != nil || !ok {
		t.Fatalf("visibility %v %v", ok, err)
	}

	updated, err := svc.IncrementStat(ctx, &voice.IncrementStatReq{Id: created.Id, Field: "like_count"})
	if err != nil || updated.LikeCount != 1 {
		t.Fatalf("stat %+v %v", updated, err)
	}

	if _, err := svc.ValidateForUser(ctx, &voice.ValidateVoiceReq{Id: created.Id, UserId: 9}); err != nil {
		t.Fatal(err)
	}

	ok, err = svc.Delete(ctx, &voice.DeleteVoiceReq{Id: created.Id, UserId: 9})
	if err != nil || !ok {
		t.Fatalf("delete %v %v", ok, err)
	}
}

func TestDescribeAIMock(t *testing.T) {
	db := testutil.OpenDB(t)
	svc := NewImpl(db, ai.New("http://example.invalid", "", "gpt"))
	got, err := svc.DescribeAI(context.Background(), &voice.DescribeReq{Name: "小雅", Prompt: "温柔"})
	if err != nil || got == "" {
		t.Fatalf("%q %v", got, err)
	}
}
