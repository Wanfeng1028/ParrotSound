package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"parrot-backend-go/kitex_gen/user"
	"parrot-backend-go/kitex_gen/user/userservice"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/kitex/client/callopt"
)

type fakeUserClient struct {
	userservice.Client
}

func (f *fakeUserClient) SendCode(ctx context.Context, email string, callOptions ...callopt.Option) (*user.SendCodeResp, error) {
	code := "123456"
	return &user.SendCodeResp{Email: email, ExpiresAt: "soon", DevMode: true, Code: &code}, nil
}
func (f *fakeUserClient) Login(ctx context.Context, req *user.LoginReq, callOptions ...callopt.Option) (*user.AuthResp, error) {
	return &user.AuthResp{Token: "tok", User: &user.User{Id: 1, Email: req.Email, Username: "Demo"}}, nil
}
func (f *fakeUserClient) SocialLogin(ctx context.Context, provider string, callOptions ...callopt.Option) (*user.AuthResp, error) {
	if provider != "google" {
		return nil, errUnsupported
	}
	return &user.AuthResp{Token: "tok", User: &user.User{Id: 2, Email: "g@x", Username: "Google 用户"}}, nil
}

type strErr string

func (e strErr) Error() string { return string(e) }

var errUnsupported = strErr("暂不支持该登录方式")

func TestAuthHandlers(t *testing.T) {
	hnd := NewHandler(&fakeUserClient{})
	h := server.New()
	h.POST("/api/auth/send-code", hnd.SendCode)
	h.POST("/api/auth/login", hnd.Login)
	h.POST("/api/auth/social-login", hnd.SocialLogin)

	body, _ := json.Marshal(map[string]string{"email": "a@example.com"})
	w := ut.PerformRequest(h.Engine, "POST", "/api/auth/send-code", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("send-code %d %s", w.Code, w.Body.String())
	}

	body, _ = json.Marshal(map[string]string{"email": "a@example.com", "password": "x"})
	w = ut.PerformRequest(h.Engine, "POST", "/api/auth/login", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 200 {
		t.Fatalf("login %d %s", w.Code, w.Body.String())
	}

	body, _ = json.Marshal(map[string]string{"provider": "unknown"})
	w = ut.PerformRequest(h.Engine, "POST", "/api/auth/social-login", &ut.Body{Body: bytes.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
	if w.Code != 400 {
		t.Fatalf("social %d %s", w.Code, w.Body.String())
	}
}
