package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestCacheGetSetDel(t *testing.T) {
	mr := miniredis.RunT(t)
	c := New("redis://" + mr.Addr())
	ctx := context.Background()
	if err := c.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	got, err := c.Get(ctx, "k")
	if err != nil || got != "v" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := c.Get(ctx, "missing"); err != ErrNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
	n, err := c.Incr(ctx, "counter")
	if err != nil || n != 1 {
		t.Fatalf("incr %d %v", n, err)
	}
	_ = c.Set(ctx, "pref:a", "1", time.Minute)
	_ = c.Set(ctx, "pref:b", "2", time.Minute)
	if err := c.DelByPrefix(ctx, "pref:"); err != nil {
		t.Fatal(err)
	}
}

func TestRemember(t *testing.T) {
	mr := miniredis.RunT(t)
	c := New("redis://" + mr.Addr())
	ctx := context.Background()
	calls := 0
	loader := func() (map[string]int, error) {
		calls++
		return map[string]int{"n": 7}, nil
	}
	v, hit, err := Remember(ctx, c, "rk", time.Minute, loader)
	if err != nil || hit || v["n"] != 7 {
		t.Fatalf("first %+v hit=%v err=%v", v, hit, err)
	}
	v, hit, err = Remember(ctx, c, "rk", time.Minute, loader)
	if err != nil || !hit || calls != 1 {
		t.Fatalf("second hit=%v calls=%d err=%v", hit, calls, err)
	}
}
