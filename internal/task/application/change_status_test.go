package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-service/internal/task/domain"
)

type changeStatusTaskRepoMock struct {
	task    *domain.Task
	getErr  error
	saved   bool
	saveErr error
}

func (m *changeStatusTaskRepoMock) Save(ctx context.Context, task *domain.Task) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.saved = true
	return nil
}

func (m *changeStatusTaskRepoMock) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.task, nil
}

func (m *changeStatusTaskRepoMock) ListByTeam(ctx context.Context, teamID int64) ([]*domain.Task, error) {
	return nil, nil
}

func TestChangeTaskStatusUseCaseExecute(t *testing.T) {
	tsk, _ := domain.NewTask("a", "b", 1, 1, 1)
	tsk.Restore(1, domain.StatusTodo, time.Now(), time.Now())
	repo := &changeStatusTaskRepoMock{task: tsk}
	uc := NewChangeTaskStatusUseCase(repo)

	if err := uc.Execute(context.Background(), 1, domain.StatusInProgress); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !repo.saved {
		t.Fatalf("expected save")
	}
}

func TestChangeTaskStatusUseCaseExecuteInvalidTransition(t *testing.T) {
	tsk, _ := domain.NewTask("a", "b", 1, 1, 1)
	tsk.Restore(1, domain.StatusDone, time.Now(), time.Now())
	repo := &changeStatusTaskRepoMock{task: tsk}
	uc := NewChangeTaskStatusUseCase(repo)

	if err := uc.Execute(context.Background(), 1, domain.StatusInProgress); err == nil {
		t.Fatalf("expected error for completed task")
	}
}

func TestChangeTaskStatusUseCaseExecuteInvalidStatus(t *testing.T) {
	tsk, _ := domain.NewTask("a", "b", 1, 1, 1)
	tsk.Restore(1, domain.StatusTodo, time.Now(), time.Now())
	repo := &changeStatusTaskRepoMock{task: tsk}
	uc := NewChangeTaskStatusUseCase(repo)

	err := uc.Execute(context.Background(), 1, domain.Status("bad_status"))
	if !errors.Is(err, domain.ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestChangeTaskStatusUseCaseExecuteGetError(t *testing.T) {
	repo := &changeStatusTaskRepoMock{getErr: errors.New("db down")}
	uc := NewChangeTaskStatusUseCase(repo)

	if err := uc.Execute(context.Background(), 1, domain.StatusTodo); err == nil {
		t.Fatalf("expected error")
	}
}
