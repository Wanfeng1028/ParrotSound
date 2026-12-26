package user_svc

import (
	"context"
	"testing"

	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
	"parrot-backend-go/kitex_gen/user"
)

func TestAuthRegisterLoginReset(t *testing.T) {
	db := testutil.OpenDB(t)
	c, _, _ := testutil.OpenRedis(t)
	svc := NewImpl(db, c, "test-secret")
	ctx := context.Background()

	codeResp, err := svc.SendCode(ctx, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !codeResp.DevMode || codeResp.Code == nil {
		t.Fatal("expected development code")
	}

	password := "pw-" + t.Name()
	auth, err := svc.Register(ctx, &user.RegisterReq{
		Email: "a@example.com", Username: "Alice", Password: password, Code: *codeResp.Code,
	})
	if err != nil {
		t.Fatal(err)
	}
	if auth.Token == "" || auth.User.Email != "a@example.com" {
		t.Fatalf("auth %+v", auth)
	}

	if _, err := svc.Register(ctx, &user.RegisterReq{
		Email: "a@example.com", Username: "Alice", Password: password, Code: *codeResp.Code,
	}); err == nil {
		t.Fatal("duplicate register should fail")
	}

	login, err := svc.Login(ctx, &user.LoginReq{Email: "a@example.com", Password: password})
	if err != nil || login.Token == "" {
		t.Fatalf("login %v %+v", err, login)
	}

	codeResp, _ = svc.SendCode(ctx, "a@example.com")
	nextPassword := password + "-next"
	ok, err := svc.ResetPassword(ctx, &user.ResetPasswordReq{
		Email: "a@example.com", Password: nextPassword, Code: *codeResp.Code,
	})
	if err != nil || !ok {
		t.Fatalf("reset %v %v", ok, err)
	}
	if _, err := svc.Login(ctx, &user.LoginReq{Email: "a@example.com", Password: nextPassword}); err != nil {
		t.Fatal(err)
	}
}

func TestSocialLoginAndNotifications(t *testing.T) {
	db := testutil.OpenDB(t)
	c, _, _ := testutil.OpenRedis(t)
	svc := NewImpl(db, c, "test-secret")
	ctx := context.Background()

	auth, err := svc.SocialLogin(ctx, "google")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SocialLogin(ctx, "unknown"); err == nil {
		t.Fatal("unknown provider should fail")
	}

	ok, err := svc.CreateNotification(ctx, &user.CreateNotificationReq{
		UserId: auth.User.Id, Type: "system", Title: "hi", Desc: "d", EventId: "evt-1",
	})
	if err != nil || !ok {
		t.Fatalf("create notif %v %v", ok, err)
	}
	_, _ = svc.CreateNotification(ctx, &user.CreateNotificationReq{
		UserId: auth.User.Id, Type: "system", Title: "hi", Desc: "d", EventId: "evt-1",
	})
	list, err := svc.GetNotifications(ctx, &user.GetListReq{UserId: auth.User.Id, Type: "all", Page: 1, PageSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 1 {
		t.Fatalf("idempotent notify total=%d", list.Total)
	}
}

func TestUpdatePasswordSecurityAnswers(t *testing.T) {
	db := testutil.OpenDB(t)
	c, _, _ := testutil.OpenRedis(t)
	svc := NewImpl(db, c, "test-secret")
	ctx := context.Background()

	u := model.User{Email: "b@example.com", Username: "Bob", PasswordHash: "x", SecurityAnswers: []byte(`{"q1":"a","q2":"b","q3":"c"}`)}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	q1, q2, q3 := "a", "b", "wrong"
	_, err := svc.UpdatePassword(ctx, &user.UpdatePasswordReq{
		UserId: int64(u.ID), Password: "n", ConfirmPassword: "n", Q1: &q1, Q2: &q2, Q3: &q3,
	})
	if err == nil {
		t.Fatal("expected security answer mismatch")
	}
}

func TestSendCodeSMTPFailureDoesNotLeakOTP(t *testing.T) {
	db := testutil.OpenDB(t)
	c, _, _ := testutil.OpenRedis(t)
	svc := NewImpl(db, c, "test-secret")
	svc.smtp.Host = "127.0.0.1"
	svc.smtp.Port = 1
	svc.smtp.From = "noreply@example.com"

	resp, err := svc.SendCode(context.Background(), "reset@example.com")
	if err == nil {
		t.Fatal("expected SMTP failure")
	}
	if resp != nil && resp.Code != nil {
		t.Fatal("OTP must not be returned when SMTP delivery fails")
	}
	if _, cacheErr := c.Get(context.Background(), codeKey("reset@example.com")); cacheErr == nil {
		t.Fatal("failed send should not leave a usable code in cache")
	}
}
