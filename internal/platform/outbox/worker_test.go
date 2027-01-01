package outbox

import (
	"testing"
	"time"
)

func TestRetryDelayExponentialAndCapped(t *testing.T) {
	base := 2 * time.Second
	maximum := 10 * time.Second
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, 2 * time.Second},
		{2, 4 * time.Second},
		{3, 8 * time.Second},
		{4, 10 * time.Second},
		{20, 10 * time.Second},
	}
	for _, tc := range cases {
		if got := RetryDelay(tc.attempt, base, maximum); got != tc.want {
			t.Errorf("RetryDelay(%d)=%s, want %s", tc.attempt, got, tc.want)
		}
	}
}

func TestRetryDelayInvalidConfiguration(t *testing.T) {
	if got := RetryDelay(2, 0, time.Second); got != 0 {
		t.Fatalf("got %s, want zero", got)
	}
	if got := RetryDelay(2, time.Second, time.Millisecond); got != 0 {
		t.Fatalf("got %s, want zero", got)
	}
}

func TestConfigValidation(t *testing.T) {
	valid := Config{BatchSize: 20, Lease: 30 * time.Second, BaseBackoff: time.Second, MaxBackoff: time.Minute, MaxAttempts: 8}
	if err := valid.validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	invalid := valid
	invalid.BatchSize = 0
	if err := invalid.validate(); err == nil {
		t.Fatal("expected invalid batch size error")
	}
}
