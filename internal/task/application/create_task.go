package application

import (
	"context"

	"task-service/internal/observability"
	"task-service/internal/task/domain"

	"go.uber.org/zap"
)

type CreateTaskUseCase struct {
	taskRepo domain.TaskRepository
	teamRepo domain.TeamRepository
}

func NewCreateTaskUseCase(
	taskRepo domain.TaskRepository,
	teamRepo domain.TeamRepository,
) *CreateTaskUseCase {
	return &CreateTaskUseCase{
		taskRepo: taskRepo,
		teamRepo: teamRepo,
	}
}

func (uc *CreateTaskUseCase) Execute(
	ctx context.Context,
	title string,
	description string,
	teamID int64,
	assigneeID int64,
	createdBy int64,
) error {
	member, err := uc.teamRepo.IsMember(ctx, teamID, assigneeID)
	if err != nil {
		observability.Logger.Error("failed to check assignee membership",
			zap.String("request_id", observability.RequestIDFromContext(ctx)),
			zap.Int64("team_id", teamID),
			zap.Int64("assignee_id", assigneeID),
			zap.Error(err),
		)
		return err
	}
	if !member {
		return domain.ErrUserNotInTeam
	}

	task, err := domain.NewTask(title, description, teamID, assigneeID, createdBy)
	if err != nil {
		return err
	}

	if err := uc.taskRepo.Save(ctx, task); err != nil {
		observability.Logger.Error("failed to save task",
			zap.String("request_id", observability.RequestIDFromContext(ctx)),
			zap.Int64("team_id", teamID),
			zap.Int64("assignee_id", assigneeID),
			zap.Error(err),
		)
		return err
	}
	return nil
}
