package domain

import "context"

type TaskRepository interface {
	Save(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id int64) (*Task, error)
	ListByTeam(ctx context.Context, teamID int64) ([]*Task, error)
}

type TeamRepository interface {
	Save(ctx context.Context, team *Team) error
	IsMember(ctx context.Context, teamID, userID int64) (bool, error)
}

type CommentRepository interface {
	Save(ctx context.Context, comment *Comment) error
	ListByTask(ctx context.Context, taskID int64) ([]*Comment, error)
}
