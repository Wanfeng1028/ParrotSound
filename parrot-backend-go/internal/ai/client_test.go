package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuildDraftFallsBackWithoutKey(t *testing.T) {
	c := New("http://example.invalid", "", "gpt-4o-mini")
	got, err := c.BuildDraft(context.Background(), "春天", "dubbing", "")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("expected mock draft")
	}
}

func TestChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"role": "assistant", "content": "你好"}},
			},
		})
	}))
	defer srv.Close()

	c := New(srv.URL, "sk-test", "gpt-4o-mini")
	got, err := c.Chat(context.Background(), "", []ChatMessage{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "你好" {
		t.Fatalf("got %q", got)
	}
}

func TestIsRetryable(t *testing.T) {
	if IsRetryable(&APIError{StatusCode: 400, Body: "bad"}) {
		t.Fatal("4xx should not retry")
	}
	if !IsRetryable(&APIError{StatusCode: 503, Body: "busy"}) {
		t.Fatal("5xx should retry")
	}
}
