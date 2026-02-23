package application

import (
	"context"

	"task-service/internal/observability"
	"task-service/internal/task/domain"

	"go.uber.org/zap"
)

type AddCommentUseCase struct {
	taskRepo    domain.TaskRepository
	commentRepo domain.CommentRepository
}

func NewAddCommentUseCase(
	taskRepo domain.TaskRepository,
	commentRepo domain.CommentRepository,
) *AddCommentUseCase {
	return &AddCommentUseCase{
		taskRepo:    taskRepo,
		commentRepo: commentRepo,
	}
}

func (uc *AddCommentUseCase) Execute(
	ctx context.Context,
	taskID int64,
	userID int64,
	text string,
) error {
	_, err := uc.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		observability.Logger.Error("failed to load task for comment",
			zap.String("request_id", observability.RequestIDFromContext(ctx)),
			zap.Int64("task_id", taskID),
			zap.Int64("user_id", userID),
			zap.Error(err),
		)
		return err
	}

	comment, err := domain.NewComment(taskID, userID, text)
	if err != nil {
		return err
	}

	if err := uc.commentRepo.Save(ctx, comment); err != nil {
		observability.Logger.Error("failed to save comment",
			zap.String("request_id", observability.RequestIDFromContext(ctx)),
			zap.Int64("task_id", taskID),
			zap.Int64("user_id", userID),
			zap.Error(err),
		)
		return err
	}
	return nil
}
