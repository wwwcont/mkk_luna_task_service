package circuitbreaker

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_OpenAndRecover(t *testing.T) {
	cb := New(2, 50*time.Millisecond)
	fail := errors.New("boom")

	if err := cb.Execute(func() error { return fail }); err == nil {
		t.Fatal("expected fail")
	}
	if err := cb.Execute(func() error { return fail }); err == nil {
		t.Fatal("expected fail")
	}
	if cb.State() != StateOpen {
		t.Fatalf("expected open, got %s", cb.State())
	}

	if err := cb.Execute(func() error { return nil }); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected open error, got %v", err)
	}

	time.Sleep(60 * time.Millisecond)
	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Fatalf("expected recovery, got %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected closed, got %s", cb.State())
	}
}
