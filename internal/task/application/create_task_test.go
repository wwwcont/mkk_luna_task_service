package application

import (
	"context"
	"errors"
	"testing"

	"task-service/internal/task/domain"
)

type mockTaskRepo struct {
	saved   bool
	saveErr error
}

func (m *mockTaskRepo) Save(ctx context.Context, task *domain.Task) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.saved = true
	return nil
}

func (m *mockTaskRepo) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	return nil, nil
}

func (m *mockTaskRepo) ListByTeam(ctx context.Context, teamID int64) ([]*domain.Task, error) {
	return nil, nil
}

type mockTeamRepo struct {
	member bool
	err    error
}

func (m *mockTeamRepo) Save(ctx context.Context, team *domain.Team) error {
	return nil
}

func (m *mockTeamRepo) IsMember(ctx context.Context, teamID, userID int64) (bool, error) {
	return m.member, m.err
}

func TestCreateTaskUseCaseExecuteSuccess(t *testing.T) {
	tRepo := &mockTaskRepo{}
	teamRepo := &mockTeamRepo{member: true}
	uc := NewCreateTaskUseCase(tRepo, teamRepo)

	if err := uc.Execute(context.Background(), "title", "desc", 1, 10, 11); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !tRepo.saved {
		t.Fatalf("expected task saved")
	}
}

func TestCreateTaskUseCaseExecuteAssigneeNotMember(t *testing.T) {
	tRepo := &mockTaskRepo{}
	teamRepo := &mockTeamRepo{member: false}
	uc := NewCreateTaskUseCase(tRepo, teamRepo)

	err := uc.Execute(context.Background(), "title", "desc", 1, 10, 11)
	if !errors.Is(err, domain.ErrUserNotInTeam) {
		t.Fatalf("expected ErrUserNotInTeam, got %v", err)
	}
}

func TestCreateTaskUseCaseExecuteMembershipError(t *testing.T) {
	tRepo := &mockTaskRepo{}
	teamRepo := &mockTeamRepo{err: errors.New("db")}
	uc := NewCreateTaskUseCase(tRepo, teamRepo)

	if err := uc.Execute(context.Background(), "title", "desc", 1, 10, 11); err == nil {
		t.Fatalf("expected err")
	}
}

func TestCreateTaskUseCaseExecuteValidationError(t *testing.T) {
	tRepo := &mockTaskRepo{}
	teamRepo := &mockTeamRepo{member: true}
	uc := NewCreateTaskUseCase(tRepo, teamRepo)

	err := uc.Execute(context.Background(), "", "desc", 1, 10, 11)
	if !errors.Is(err, domain.ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestCreateTaskUseCaseExecuteSaveError(t *testing.T) {
	tRepo := &mockTaskRepo{saveErr: errors.New("insert failed")}
	teamRepo := &mockTeamRepo{member: true}
	uc := NewCreateTaskUseCase(tRepo, teamRepo)

	if err := uc.Execute(context.Background(), "title", "desc", 1, 10, 11); err == nil {
		t.Fatalf("expected error")
	}
}
