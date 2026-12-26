package config

import "testing"

func TestRedisAddr(t *testing.T) {
	cases := map[string]string{
		"redis://localhost:6379":     "localhost:6379",
		"redis://:pass@redis:6379/0": "redis:6379",
		"127.0.0.1:6379":             "127.0.0.1:6379",
		"":                           "127.0.0.1:6379",
	}
	for in, want := range cases {
		if got := RedisAddr(in); got != want {
			t.Fatalf("RedisAddr(%q)=%q want %q", in, got, want)
		}
	}
}

func TestAIConfigured(t *testing.T) {
	cfg := &Config{}
	if cfg.AIConfigured() {
		t.Fatal("empty key should be unconfigured")
	}
	cfg.AIAPIKey = "sk-test"
	if !cfg.AIConfigured() {
		t.Fatal("expected configured")
	}
}
