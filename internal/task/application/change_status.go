package application

import (
	"context"

	"task-service/internal/task/domain"
)

type ChangeTaskStatusUseCase struct {
	taskRepo domain.TaskRepository
}

func NewChangeTaskStatusUseCase(
	taskRepo domain.TaskRepository,
) *ChangeTaskStatusUseCase {
	return &ChangeTaskStatusUseCase{
		taskRepo: taskRepo,
	}
}

func (uc *ChangeTaskStatusUseCase) Execute(
	ctx context.Context,
	taskID int64,
	newStatus domain.Status,
) error {

	task, err := uc.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.ChangeStatus(newStatus); err != nil {
		return err
	}

	return uc.taskRepo.Save(ctx, task)
}
