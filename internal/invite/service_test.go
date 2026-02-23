package invite

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-service/internal/pkg/circuitbreaker"
)

type senderStub struct {
	err   error
	calls int
}

func (s *senderStub) SendTeamInvite(ctx context.Context, teamID, userID int64) error {
	s.calls++
	return s.err
}

func TestServiceSendTeamInviteSuccess(t *testing.T) {
	sender := &senderStub{}
	svc := NewService(sender, circuitbreaker.New(3, time.Second))

	err := svc.SendTeamInvite(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("expected sender call once, got %d", sender.calls)
	}
}

func TestServiceSendTeamInviteWrappedError(t *testing.T) {
	sender := &senderStub{err: errors.New("smtp down")}
	svc := NewService(sender, circuitbreaker.New(3, time.Second))

	err := svc.SendTeamInvite(context.Background(), 1, 2)
	if err == nil {
		t.Fatalf("expected error")
	}
	if sender.calls != 1 {
		t.Fatalf("expected sender call once, got %d", sender.calls)
	}
}
