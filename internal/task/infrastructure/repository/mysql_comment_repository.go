package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task-service/internal/observability"
	"task-service/internal/task/domain"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type MySQLCommentRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewMySQLCommentRepository(db *sql.DB, redisClient *redis.Client) *MySQLCommentRepository {
	return &MySQLCommentRepository{db: db, redis: redisClient}
}

func (r *MySQLCommentRepository) Save(ctx context.Context, comment *domain.Comment) error {
	start := time.Now()
	query := `INSERT INTO task_comments (task_id, user_id, comment, created_at) VALUES (?, ?, ?, NOW())`
	_, err := r.db.ExecContext(ctx, query, comment.TaskID(), comment.UserID(), comment.Text())
	observeDB("insert_task_comment", start, err)
	if err != nil {
		observability.AppErrorsTotal.WithLabelValues("repo", "save_comment").Inc()
		observability.Logger.Error("failed to insert comment", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", comment.TaskID()), zap.Error(err))
		return err
	}

	if r.redis != nil {
		teamID, err := r.resolveTeamIDByTask(ctx, comment.TaskID())
		if err == nil {
			_ = bumpTeamCacheVersion(ctx, r.redis, teamID)
		}
	}
	return nil
}

func (r *MySQLCommentRepository) ListByTask(ctx context.Context, taskID int64) ([]*domain.Comment, error) {
	start := time.Now()
	query := `SELECT id, task_id, user_id, comment, created_at FROM task_comments WHERE task_id = ? ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, query, taskID)
	observeDB("list_task_comments", start, err)
	if err != nil {
		observability.AppErrorsTotal.WithLabelValues("repo", "list_comments").Inc()
		observability.Logger.Error("failed to list comments", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", taskID), zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	comments := make([]*domain.Comment, 0)
	for rows.Next() {
		var id, tID, uID int64
		var text string
		var createdAt time.Time
		if err := rows.Scan(&id, &tID, &uID, &text, &createdAt); err != nil {
			return nil, err
		}
		c := &domain.Comment{}
		c.Restore(id, tID, uID, text, createdAt)
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (r *MySQLCommentRepository) resolveTeamIDByTask(ctx context.Context, taskID int64) (int64, error) {
	start := time.Now()
	var teamID int64
	err := r.db.QueryRowContext(ctx, `SELECT team_id FROM tasks WHERE id = ?`, taskID).Scan(&teamID)
	observeDB("select_team_id_by_task", start, err)
	if err != nil {
		return 0, fmt.Errorf("failed to resolve team id by task: %w", err)
	}
	return teamID, nil
}
