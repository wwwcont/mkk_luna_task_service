package application

import (
	"context"

	"task-service/internal/task/domain"
)

type ListTasksUseCase struct {
	taskRepo domain.TaskRepository
}

func NewListTasksUseCase(
	taskRepo domain.TaskRepository,
) *ListTasksUseCase {
	return &ListTasksUseCase{
		taskRepo: taskRepo,
	}
}

func (uc *ListTasksUseCase) Execute(
	ctx context.Context,
	teamID int64,
) ([]*domain.Task, error) {

	return uc.taskRepo.ListByTeam(ctx, teamID)
}
