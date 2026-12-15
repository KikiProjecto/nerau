package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOfflineSelfTestRequiresLiveContext(t *testing.T) {
	if _, err := RunOfflineSelfTest(nil); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RunOfflineSelfTest(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context error = %v", err)
	}
	expired, expire := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer expire()
	if _, err := RunOfflineSelfTest(expired); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired context error = %v", err)
	}
}
