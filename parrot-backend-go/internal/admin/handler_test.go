package admin

import (
	"bytes"
	"encoding/json"
	"testing"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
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
