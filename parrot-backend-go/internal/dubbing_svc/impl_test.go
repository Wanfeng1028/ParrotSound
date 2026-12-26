package dubbing_svc

import (
	"context"
	"testing"

	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/task"
	"parrot-backend-go/internal/testutil"
	"parrot-backend-go/kitex_gen/dubbing"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/kitex/client/callopt"
)

type fakeVoiceClient struct {
	voiceservice.Client
}

func (f *fakeVoiceClient) ListPublic(ctx context.Context, req *voice.ListPublicReq, callOptions ...callopt.Option) ([]*voice.Voice, error) {
	return []*voice.Voice{{Id: 1, Name: "公开", Tag: "女声", CoverUrl: "", SampleAudioUrl: "/api/media/demo-audio"}}, nil
}
func (f *fakeVoiceClient) ListByUser(ctx context.Context, userId int64, callOptions ...callopt.Option) ([]*voice.Voice, error) {
	return []*voice.Voice{{Id: 2, UserId: userId, Name: "私有", Tag: "男声"}}, nil
}
func (f *fakeVoiceClient) ValidateForUser(ctx context.Context, req *voice.ValidateVoiceReq, callOptions ...callopt.Option) (*voice.Voice, error) {
	if req.Id == 99 {
		return nil, errInvalidVoice
	}
	return &voice.Voice{Id: req.Id, Name: "ok"}, nil
}

var errInvalidVoice = errString("请选择有效的音色")

type errString string

func (e errString) Error() string { return string(e) }

func TestGetOptionsAndRecords(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := task.NewQueue(db, redisURL)
	defer q.Close()
	cfg := &config.Config{AIModels: []string{"gpt-4o-mini"}, AIDefaultModel: "gpt-4o-mini"}
	svc := NewImpl(db, q, ai.New("", "", "gpt-4o-mini"), cfg, &fakeVoiceClient{})

	opts, err := svc.GetOptions(context.Background(), &dubbing.GetOptionsReq{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.Voices) != 2 || opts.CurrentModel == nil {
		t.Fatalf("%+v", opts)
	}

	db.Create(&model.Job{UserID: 1, Type: "audio", Title: "hello", Text: "world", Status: "completed"})
	recs, err := svc.GetRecords(context.Background(), &dubbing.GetRecordsReq{UserID: 1, Page: 1, PageSize: 12})
	if err != nil || recs.Total != 1 {
		t.Fatalf("%+v %v", recs, err)
	}

	if _, err := svc.CreatePreview(context.Background(), &dubbing.PreviewReq{UserID: 1, Text: "hi", VoiceID: 99}); err == nil {
		t.Fatal("invalid voice should fail")
	}
	created, err := svc.GenerateDraft(context.Background(), &dubbing.GenerateDraftReq{UserID: 1, Prompt: "写一段开场"})
	if err != nil || created.TaskId == "" {
		t.Fatalf("%+v %v", created, err)
	}
}
