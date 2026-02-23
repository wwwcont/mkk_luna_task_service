package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-service/internal/task/domain"
)

type addCommentTaskRepoMock struct {
	getErr error
}

func (m *addCommentTaskRepoMock) Save(ctx context.Context, task *domain.Task) error {
	return nil
}

func (m *addCommentTaskRepoMock) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	t, _ := domain.NewTask("t", "d", 1, 1, 1)
	t.Restore(1, domain.StatusTodo, time.Now(), time.Now())
	return t, nil
}

func (m *addCommentTaskRepoMock) ListByTeam(ctx context.Context, teamID int64) ([]*domain.Task, error) {
	return nil, nil
}

type commentRepoMock struct {
	saved   bool
	saveErr error
}

func (m *commentRepoMock) Save(ctx context.Context, c *domain.Comment) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.saved = true
	return nil
}

func (m *commentRepoMock) ListByTask(ctx context.Context, taskID int64) ([]*domain.Comment, error) {
	return nil, nil
}

func TestAddCommentUseCaseExecute(t *testing.T) {
	uc := NewAddCommentUseCase(&addCommentTaskRepoMock{}, &commentRepoMock{})
	if err := uc.Execute(context.Background(), 1, 1, "ok"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestAddCommentUseCaseTaskNotFound(t *testing.T) {
	uc := NewAddCommentUseCase(&addCommentTaskRepoMock{getErr: errors.New("nf")}, &commentRepoMock{})
	if err := uc.Execute(context.Background(), 1, 1, "ok"); err == nil {
		t.Fatalf("expected err")
	}
}

func TestAddCommentUseCaseValidationError(t *testing.T) {
	uc := NewAddCommentUseCase(&addCommentTaskRepoMock{}, &commentRepoMock{})

	err := uc.Execute(context.Background(), 1, 1, "")
	if !errors.Is(err, domain.ErrEmptyComment) {
		t.Fatalf("expected ErrEmptyComment, got %v", err)
	}
}

func TestAddCommentUseCaseSaveError(t *testing.T) {
	uc := NewAddCommentUseCase(&addCommentTaskRepoMock{}, &commentRepoMock{saveErr: errors.New("save failed")})
	if err := uc.Execute(context.Background(), 1, 1, "ok"); err == nil {
		t.Fatalf("expected error")
	}
}
