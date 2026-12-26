package middleware

import (
	"context"
	"testing"

	"parrot-backend-go/internal/model"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func TestJWTAuth(t *testing.T) {
	secret := "unit-secret"
	token, err := CreateToken(&model.User{ID: 12, Email: "u@example.com"}, secret)
	if err != nil {
		t.Fatal(err)
	}

	h := server.New()
	h.GET("/me", JWTAuth(secret), func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, map[string]interface{}{"userID": c.MustGet("userID")})
	})

	w := ut.PerformRequest(h.Engine, "GET", "/me", nil)
	if w.Code != 401 {
		t.Fatalf("missing token status %d", w.Code)
	}

	w = ut.PerformRequest(h.Engine, "GET", "/me", nil, ut.Header{Key: "Authorization", Value: "Bearer " + token})
	if w.Code != 200 {
		t.Fatalf("valid token status %d body %s", w.Code, w.Body.String())
	}
}
