package teaching

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/task"
	"parrot-backend-go/internal/testutil"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
)

func TestSaveAndListProjects(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := task.NewQueue(db, redisURL)
	defer q.Close()
	cfg := &config.Config{AIModels: []string{"gpt-4o-mini"}, AIDefaultModel: "gpt-4o-mini", AIProvider: "openai-compatible"}
	hnd := NewHandler(db, q, cfg)

	h := server.New()
	h.POST("/projects", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(7))
		hnd.SaveProject(ctx, c)
	})
	h.GET("/projects", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(7))
		hnd.ListProjects(ctx, c)
	})
	h.POST("/generate", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(7))
		hnd.Generate(ctx, c)
	})

	body, _ := json.Marshal(map[string]interface{}{"title": "课件", "script": "讲稿"})
	w := ut.PerformRequest(h.Engine, "POST", "/projects", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("save %d %s", w.Code, w.Body.String())
	}

	w = ut.PerformRequest(h.Engine, "GET", "/projects?page=1&pageSize=12", nil)
	if w.Code != 200 {
		t.Fatalf("list %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	items := data["items"].(map[string]interface{})
	if items["total"].(float64) != 1 {
		t.Fatalf("expected nested pagination, got %#v", data)
	}

	gen, _ := json.Marshal(map[string]interface{}{"title": "课件", "script": "讲稿", "ratio": "16:9"})
	w = ut.PerformRequest(h.Engine, "POST", "/generate", &ut.Body{Body: bytes.NewReader(gen), Len: len(gen)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("generate %d %s", w.Code, w.Body.String())
	}
}

func TestGenerateRejectsForeignPrivateVoice(t *testing.T) {
	db := testutil.OpenDB(t)
	_, redisURL, _ := testutil.OpenRedis(t)
	q := task.NewQueue(db, redisURL)
	defer q.Close()
	cfg := &config.Config{AIModels: []string{"gpt-4o-mini"}, AIDefaultModel: "gpt-4o-mini"}
	hnd := NewHandler(db, q, cfg)

	voice := model.Voice{UserID: 99, Name: "私有", Visibility: "private", SampleAudioURL: "/uploads/secret.wav"}
	if err := db.Create(&voice).Error; err != nil {
		t.Fatal(err)
	}

	h := server.New()
	h.POST("/generate", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(7))
		hnd.Generate(ctx, c)
	})

	body, _ := json.Marshal(map[string]interface{}{"title": "课件", "script": "讲稿", "voiceId": voice.ID})
	w := ut.PerformRequest(h.Engine, "POST", "/generate", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 404 {
		t.Fatalf("expected 404, got %d %s", w.Code, w.Body.String())
	}
}
