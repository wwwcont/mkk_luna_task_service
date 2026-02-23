package application

import (
	"context"
	"errors"
	"testing"

	"task-service/internal/task/domain"
)

type listTaskRepoMock struct{ err error }

func (m *listTaskRepoMock) Save(ctx context.Context, task *domain.Task) error { return nil }
func (m *listTaskRepoMock) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	return nil, nil
}
func (m *listTaskRepoMock) ListByTeam(ctx context.Context, teamID int64) ([]*domain.Task, error) {
	if m.err != nil {
		return nil, m.err
	}
	t, _ := domain.NewTask("a", "b", teamID, 1, 1)
	return []*domain.Task{t}, nil
}

func TestListTasksUseCase_Execute(t *testing.T) {
	uc := NewListTasksUseCase(&listTaskRepoMock{})
	res, err := uc.Execute(context.Background(), 99)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected one task")
	}
}

func TestListTasksUseCase_Execute_Error(t *testing.T) {
	uc := NewListTasksUseCase(&listTaskRepoMock{err: errors.New("db")})
	if _, err := uc.Execute(context.Background(), 99); err == nil {
		t.Fatalf("expected err")
	}
}
