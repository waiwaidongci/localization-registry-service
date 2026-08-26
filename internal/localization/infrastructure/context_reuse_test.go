package infrastructure

import (
	"context"
	"testing"
	"time"
)

func TestTTLCacheGetRespectsDeadline(t *testing.T) {
	c := NewTTLCache(time.Minute)
	c.Set(context.Background(), "k", []byte("v"), "e")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, ok := c.Get(ctx, "k"); ok {
		t.Fatal("canceled context should not read the cached item")
	}
}

func TestLocalLockAcquireHonorsContext(t *testing.T) {
	l := NewLocalLock()
	release, err := l.Acquire(context.Background(), "k")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := l.Acquire(ctx, "k")
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("held key with canceled context should return an error")
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("Acquire did not honor cancellation")
	}
}

func TestStaticHealthPingRespectsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (StaticHealth{Ready: true}).Ping(ctx); err == nil {
		t.Fatal("canceled context should return an error from Ping")
	}
}

func TestAuditSinkAppendRespectsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var sink AuditSink
	if err := sink.Append(ctx, AuditRecord{Topic: "t"}); err == nil {
		t.Fatal("canceled context should return an error from Append")
	}
}
