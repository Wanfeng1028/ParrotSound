package user

import (
	"context"
	"encoding/json"
	"testing"

	"parrot-backend-go/internal/testutil"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/kitex/client/callopt"
)

type failingVoiceClient struct {
	voiceservice.Client
}

func (f *failingVoiceClient) ListByUser(ctx context.Context, userId int64, callOptions ...callopt.Option) ([]*voice.Voice, error) {
	return nil, errVoiceDown
}

type strErr string

func (e strErr) Error() string { return string(e) }

var errVoiceDown = strErr("voice down")

func TestGetHistorySurfacesVoiceServiceError(t *testing.T) {
	db := testutil.OpenDB(t)
	hnd := NewHandler(db, nil, &failingVoiceClient{}, nil)

	h := server.New()
	h.GET("/history", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(1))
		hnd.GetHistory(ctx, c)
	})

	w := ut.PerformRequest(h.Engine, "GET", "/history?type=all", nil)
	if w.Code != 500 {
		t.Fatalf("expected 500, got %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["msg"] != "声音服务暂时不可用" {
		t.Fatalf("unexpected body %s", w.Body.String())
	}
}
