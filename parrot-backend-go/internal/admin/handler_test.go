package admin

import (
	"bytes"
	"encoding/json"
	"testing"

	"context"
	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
	"parrot-backend-go/kitex_gen/user/userservice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/kitex/client/callopt"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminLogin(t *testing.T) {
	db := testutil.OpenDB(t)
	password := "pw-" + t.Name()
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
	db.Create(&model.Admin{Username: "admin", PasswordHash: string(hash), Status: "active"})

	hnd := NewHandler(db, &config.Config{JWTSecret: "admin-secret"}, nil, nil)
	h := server.New()
	h.POST("/login", hnd.Login)

	body, _ := json.Marshal(map[string]string{"username": "admin", "password": password})
	w := ut.PerformRequest(h.Engine, "POST", "/login", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("login %d %s", w.Code, w.Body.String())
	}

	body, _ = json.Marshal(map[string]string{"username": "admin", "password": "bad"})
	w = ut.PerformRequest(h.Engine, "POST", "/login", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 400 {
		t.Fatalf("bad password %d", w.Code)
	}
}

type stubUserClient struct{ userservice.Client }

func (s *stubUserClient) CountAll(ctx context.Context, callOptions ...callopt.Option) (int64, error) {
	return 3, nil
}

type stubVoiceClient struct{ voiceservice.Client }

func (s *stubVoiceClient) CountAll(ctx context.Context, callOptions ...callopt.Option) (int64, error) {
	return 0, nil
}
func (s *stubVoiceClient) CountByVisibility(ctx context.Context, visibility string, callOptions ...callopt.Option) (int64, error) {
	return 0, nil
}

func TestStatsCountsUserStatuses(t *testing.T) {
	db := testutil.OpenDB(t)
	db.Create(&model.User{Email: "a@example.com", Username: "A", PasswordHash: "x", Status: "active"})
	db.Create(&model.User{Email: "b@example.com", Username: "B", PasswordHash: "x", Status: "disabled"})
	db.Create(&model.User{Email: "c@example.com", Username: "C", PasswordHash: "x", Status: "banned"})

	hnd := NewHandler(db, &config.Config{JWTSecret: "admin-secret"}, &stubVoiceClient{}, &stubUserClient{})
	h := server.New()
	h.GET("/stats", hnd.Stats)

	w := ut.PerformRequest(h.Engine, "GET", "/stats", nil)
	if w.Code != 200 {
		t.Fatalf("stats %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	overview := resp["data"].(map[string]interface{})["overview"].(map[string]interface{})
	if overview["activeUserCount"].(float64) != 1 {
		t.Fatalf("activeUserCount=%v", overview["activeUserCount"])
	}
	if overview["bannedUserCount"].(float64) != 2 {
		t.Fatalf("bannedUserCount=%v", overview["bannedUserCount"])
	}
}
