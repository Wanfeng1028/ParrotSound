package community

import (
	"context"
	"encoding/json"
	"testing"

	"parrot-backend-go/kitex_gen/user"
	"parrot-backend-go/kitex_gen/user/userservice"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/kitex/client/callopt"
)

type fakeVoice struct{ voiceservice.Client }

func (f *fakeVoice) ListPublic(ctx context.Context, req *voice.ListPublicReq, callOptions ...callopt.Option) ([]*voice.Voice, error) {
	return []*voice.Voice{{Id: 1, UserId: 2, Name: "小雅", Description: "温柔", Language: "cn", LikeCount: 3, PlayCount: 9, CreatedAt: "2026-01-01"}}, nil
}
func (f *fakeVoice) GetRankings(ctx context.Context, req *voice.RankingsReq, callOptions ...callopt.Option) (*voice.PaginatedVoices, error) {
	return &voice.PaginatedVoices{Items: []*voice.Voice{{Id: 1, UserId: 2, Name: "小雅", LikeCount: 3}}, Total: 1, Page: 1, PageSize: 5}, nil
}
func (f *fakeVoice) IncrementStat(ctx context.Context, req *voice.IncrementStatReq, callOptions ...callopt.Option) (*voice.Voice, error) {
	return &voice.Voice{Id: req.Id, UserId: 2, Name: "小雅", UseCount: 1}, nil
}

type fakeUser struct{ userservice.Client }

func (f *fakeUser) GetUsersByIDs(ctx context.Context, ids []int64, callOptions ...callopt.Option) ([]*user.User, error) {
	return []*user.User{{Id: 2, Username: "Muse"}}, nil
}
func (f *fakeUser) CreateInteraction(ctx context.Context, req *user.CreateInteractionReq, callOptions ...callopt.Option) (bool, error) {
	return true, nil
}
func (f *fakeUser) CreateNotification(ctx context.Context, req *user.CreateNotificationReq, callOptions ...callopt.Option) (bool, error) {
	return true, nil
}

func TestCommunityListAndUse(t *testing.T) {
	hnd := NewHandler(&fakeVoice{}, &fakeUser{})
	h := server.New()
	h.GET("/voices", hnd.ListVoices)
	h.POST("/voices/:id/use", func(ctx context.Context, c *app.RequestContext) {
		c.Set("userID", uint(8))
		hnd.Use(ctx, c)
	})

	w := ut.PerformRequest(h.Engine, "GET", "/voices?page=1&pageSize=12", nil)
	if w.Code != 200 {
		t.Fatalf("list %d %s", w.Code, w.Body.String())
	}

	w = ut.PerformRequest(h.Engine, "POST", "/voices/1/use", nil)
	if w.Code != 200 {
		t.Fatalf("use %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["voiceId"].(float64) != 1 {
		t.Fatalf("use payload %#v", data)
	}
}
