package bus

import (
	"testing"
	"time"
)

func TestRetryDelay(t *testing.T) {
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second}
	for i, delay := range want {
		got, retry := retryDelay(i + 1)
		if !retry || got != delay {
			t.Fatalf("attempt %d: got (%s, %v), want (%s, true)", i+1, got, retry, delay)
		}
	}

	for _, attempt := range []int{maxAttempts, maxAttempts + 1} {
		if _, retry := retryDelay(attempt); retry {
			t.Fatalf("attempt %d: expected no retry", attempt)
		}
	}
}
