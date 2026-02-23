package invite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"task-service/internal/pkg/circuitbreaker"
)

type EmailSender interface {
	SendTeamInvite(ctx context.Context, teamID, userID int64) error
}

type MockEmailSender struct{}

func (m *MockEmailSender) SendTeamInvite(ctx context.Context, teamID, userID int64) error {
	if os.Getenv("MOCK_EMAIL_FAIL") == "1" {
		return errors.New("mock email service unavailable")
	}
	_ = ctx
	return nil
}

type Service struct {
	sender EmailSender
	cb     *circuitbreaker.CircuitBreaker
}

func NewService(sender EmailSender, cb *circuitbreaker.CircuitBreaker) *Service {
	return &Service{sender: sender, cb: cb}
}

func (s *Service) SendTeamInvite(ctx context.Context, teamID, userID int64) error {
	return s.cb.Execute(func() error {
		if err := s.sender.SendTeamInvite(ctx, teamID, userID); err != nil {
			return fmt.Errorf("send invite email: %w", err)
		}
		return nil
	})
}
