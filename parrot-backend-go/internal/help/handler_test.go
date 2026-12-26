package help

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func TestTutorialsAndFeedback(t *testing.T) {
	db := testutil.OpenDB(t)
	db.Create(&model.Tutorial{Category: "guide", Title: "开始", Duration: "1分钟", Summary: "s", Content: "c"})
	hnd := NewHandler(db)

	h := server.New()
	h.GET("/api/help/tutorials", hnd.ListTutorials)
	h.GET("/api/help/tutorials/:id", hnd.GetTutorial)
	h.POST("/api/help/feedback", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(1))
		hnd.SubmitFeedback(ctx, c)
	})

	w := ut.PerformRequest(h.Engine, "GET", "/api/help/tutorials?page=1&pageSize=12", nil)
	if w.Code != 200 {
		t.Fatalf("list %d %s", w.Code, w.Body.String())
	}

	body, _ := json.Marshal(map[string]string{"content": "很好用", "usageTime": "不到 1 个月"})
	w = ut.PerformRequest(h.Engine, "POST", "/api/help/feedback", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("feedback %d %s", w.Code, w.Body.String())
	}
	var outbox int64
	db.Model(&model.EventOutbox{}).Count(&outbox)
	if outbox != 1 {
		t.Fatalf("outbox %d", outbox)
	}
	_ = consts.StatusOK
}
