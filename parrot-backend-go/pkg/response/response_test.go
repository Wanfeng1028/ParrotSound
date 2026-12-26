package response

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
)

func TestOKAndPaginatedAndTaskCreated(t *testing.T) {
	h := server.New()
	h.GET("/ok", func(ctx context.Context, c *app.RequestContext) {
		OK(c, map[string]string{"hello": "world"}, "done")
	})
	h.GET("/page", func(ctx context.Context, c *app.RequestContext) {
		Paginated(c, []int{1, 2}, 2, 1, 12)
	})
	h.GET("/task", func(ctx context.Context, c *app.RequestContext) {
		TaskCreated(c, "tid-1")
	})
	h.GET("/fail", func(ctx context.Context, c *app.RequestContext) {
		Fail401(c, "请先登录")
	})

	w := ut.PerformRequest(h.Engine, "GET", "/ok", nil)
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	var body Response
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != 200 || body.Msg != "done" {
		t.Fatalf("unexpected body: %+v", body)
	}

	w = ut.PerformRequest(h.Engine, "GET", "/page", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	data, _ := json.Marshal(body.Data)
	var page PaginatedData
	_ = json.Unmarshal(data, &page)
	if page.Total != 2 || page.Page != 1 || page.PageSize != 12 {
		t.Fatalf("page %+v", page)
	}

	w = ut.PerformRequest(h.Engine, "GET", "/task", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	data, _ = json.Marshal(body.Data)
	var task map[string]string
	_ = json.Unmarshal(data, &task)
	if task["taskId"] != "tid-1" || task["status"] != "queued" {
		t.Fatalf("task %+v", task)
	}

	w = ut.PerformRequest(h.Engine, "GET", "/fail", nil)
	if w.Code != 401 {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
