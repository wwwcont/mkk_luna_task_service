package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"task-service/internal/observability"
	"task-service/internal/task/domain"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type TeamDoneStats struct {
	TeamID            int64  `json:"team_id"`
	TeamName          string `json:"team_name"`
	MembersCount      int64  `json:"members_count"`
	DoneTasksLast7Day int64  `json:"done_tasks_last_7_days"`
}

type TeamTopCreator struct {
	TeamID      int64  `json:"team_id"`
	TeamName    string `json:"team_name"`
	UserID      int64  `json:"user_id"`
	UserEmail   string `json:"user_email"`
	TasksCount  int64  `json:"tasks_count"`
	TeamRankPos int64  `json:"rank"`
}

type TaskIntegrityIssue struct {
	TaskID      int64  `json:"task_id"`
	TaskTitle   string `json:"task_title"`
	TeamID      int64  `json:"team_id"`
	AssigneeID  int64  `json:"assignee_id"`
	AssigneeRef string `json:"assignee_ref"`
}

type TaskHistoryEntry struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	ChangedBy int64     `json:"changed_by"`
	Field     string    `json:"field"`
	OldValue  string    `json:"old_value"`
	NewValue  string    `json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
}

type MySQLTaskRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewMySQLTaskRepository(db *sql.DB, redisClient *redis.Client) *MySQLTaskRepository {
	return &MySQLTaskRepository{db: db, redis: redisClient}
}

func observeDB(operation string, start time.Time, err error) {
	observability.DBQueryDurationSeconds.WithLabelValues(operation).Observe(time.Since(start).Seconds())
	result := "ok"
	if err != nil {
		result = "error"
		observability.AppErrorsTotal.WithLabelValues("db", operation).Inc()
	}
	observability.DBQueriesTotal.WithLabelValues(operation, result).Inc()
}

func observeRedis(op string, start time.Time, err error) {
	observeRedisWithResult(op, "ok", start, err)
}

func observeRedisWithResult(op, result string, start time.Time, err error) {
	observability.RedisOpDurationSeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
	if err != nil {
		result = "error"
		observability.AppErrorsTotal.WithLabelValues("redis", op).Inc()
	}
	observability.RedisOpsTotal.WithLabelValues(op, result).Inc()
}

func cacheVersionKey(teamID int64) string {
	return fmt.Sprintf("tasks:team:%d:ver", teamID)
}

func getTeamCacheVersion(ctx context.Context, redisClient *redis.Client, teamID int64) int64 {
	if redisClient == nil || teamID == 0 {
		return 0
	}
	start := time.Now()
	val, err := redisClient.Get(ctx, cacheVersionKey(teamID)).Result()
	if err == redis.Nil {
		observeRedisWithResult("get_version", "miss", start, nil)
		return 0
	}
	observeRedis("get_version", start, err)
	if err != nil {
		return 0
	}
	v, parseErr := strconv.ParseInt(val, 10, 64)
	if parseErr != nil {
		return 0
	}
	return v
}

func bumpTeamCacheVersion(ctx context.Context, redisClient *redis.Client, teamID int64) error {
	if redisClient == nil || teamID == 0 {
		return nil
	}
	start := time.Now()
	err := redisClient.Incr(ctx, cacheVersionKey(teamID)).Err()
	observeRedis("incr_version", start, err)
	return err
}

func (r *MySQLTaskRepository) Save(ctx context.Context, task *domain.Task) error {
	start := time.Now()
	query := `INSERT INTO tasks (title, description, status, team_id, assignee_id, created_at, updated_at, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, task.Title(), task.Description(), string(task.Status()), task.TeamID(), task.AssigneeID(), time.Now(), time.Now(), task.CreatedBy())
	observeDB("insert_task", start, err)
	if err != nil {
		observability.AppErrorsTotal.WithLabelValues("repo", "save_task").Inc()
		observability.Logger.Error("failed to insert task", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("team_id", task.TeamID()), zap.Error(err))
		return err
	}
	_ = bumpTeamCacheVersion(ctx, r.redis, task.TeamID())
	return nil
}

func (r *MySQLTaskRepository) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	start := time.Now()
	query := `SELECT id, title, description, status, team_id, assignee_id, created_at, updated_at, created_by FROM tasks WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)
	var taskID, teamID, assigneeID, createdBy int64
	var title, desc, status string
	var createdAt, updatedAt time.Time
	err := row.Scan(&taskID, &title, &desc, &status, &teamID, &assigneeID, &createdAt, &updatedAt, &createdBy)
	observeDB("select_task_by_id", start, err)
	if err != nil {
		observability.Logger.Error("failed to load task", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", id), zap.Error(err))
		return nil, err
	}

	task, err := domain.NewTask(title, desc, teamID, assigneeID, createdBy)
	if err != nil {
		observability.Logger.Error("failed to restore task", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", taskID), zap.Error(err))
		return nil, err
	}
	task.Restore(taskID, domain.Status(status), createdAt, updatedAt)
	return task, nil
}

func (r *MySQLTaskRepository) ListByTeam(ctx context.Context, teamID int64) ([]*domain.Task, error) {
	return r.ListByFilter(ctx, teamID, "", 0, 100, 0)
}

func (r *MySQLTaskRepository) ListByFilter(ctx context.Context, teamID int64, status string, assigneeID int64, limit, offset int) ([]*domain.Task, error) {
	return r.ListByFilterWithCache(ctx, teamID, status, assigneeID, limit, offset, true)
}

func (r *MySQLTaskRepository) ListByFilterWithCache(ctx context.Context, teamID int64, status string, assigneeID int64, limit, offset int, useCache bool) ([]*domain.Task, error) {
	version := getTeamCacheVersion(ctx, r.redis, teamID)
	cacheKey := fmt.Sprintf("tasks:team:%d:v%d:status:%s:assignee:%d:limit:%d:offset:%d", teamID, version, status, assigneeID, limit, offset)
	if useCache && r.redis != nil {
		start := time.Now()
		data, err := r.redis.Get(ctx, cacheKey).Result()
		if err == nil {
			observeRedisWithResult("get_list_cache", "ok", start, nil)
			var tasks []*domain.Task
			unmarshalErr := json.Unmarshal([]byte(data), &tasks)
			if unmarshalErr == nil {
				return tasks, nil
			}
			observability.Logger.Warn("failed to decode cached tasks", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.String("cache_key", cacheKey), zap.Error(unmarshalErr))
		} else if err == redis.Nil {
			observeRedisWithResult("get_list_cache", "miss", start, nil)
		} else {
			observeRedis("get_list_cache", start, err)
		}
	}

	query := `SELECT id, title, description, status, team_id, assignee_id, created_by, created_at, updated_at FROM tasks WHERE 1=1`
	args := []interface{}{}
	if teamID != 0 {
		query += " AND team_id = ?"
		args = append(args, teamID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	if assigneeID != 0 {
		query += " AND assignee_id = ?"
		args = append(args, assigneeID)
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	startDB := time.Now()
	rows, err := r.db.QueryContext(ctx, query, args...)
	observeDB("list_tasks_filter", startDB, err)
	if err != nil {
		observability.Logger.Error("failed to query tasks", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("team_id", teamID), zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*domain.Task, 0)
	for rows.Next() {
		var id, teamIDDB, assigneeIDDB, createdBy int64
		var title, desc, statusDB string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &title, &desc, &statusDB, &teamIDDB, &assigneeIDDB, &createdBy, &createdAt, &updatedAt); err != nil {
			observability.Logger.Error("failed to scan task row", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Error(err))
			return nil, err
		}
		task, err := domain.NewTask(title, desc, teamIDDB, assigneeIDDB, createdBy)
		if err != nil {
			return nil, err
		}
		task.Restore(id, domain.Status(statusDB), createdAt, updatedAt)
		tasks = append(tasks, task)
	}

	if useCache && r.redis != nil {
		if b, err := json.Marshal(tasks); err == nil {
			start := time.Now()
			setErr := r.redis.Set(ctx, cacheKey, b, 5*time.Minute).Err()
			observeRedis("set_list_cache", start, setErr)
		}
	}
	return tasks, nil
}

func (r *MySQLTaskRepository) UpdateTask(ctx context.Context, taskID, changedBy int64, title, description, status string, assigneeID int64) error {
	start := time.Now()
	var oldTitle, oldDescription, oldStatus string
	var oldAssignee, teamID int64
	err := r.db.QueryRowContext(ctx, `SELECT title, description, status, assignee_id, team_id FROM tasks WHERE id = ?`, taskID).Scan(&oldTitle, &oldDescription, &oldStatus, &oldAssignee, &teamID)
	observeDB("select_task_for_update", start, err)
	if err != nil {
		observability.Logger.Error("failed to load task before update", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", taskID), zap.Error(err))
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		observability.Logger.Error("failed to update task", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", taskID), zap.Error(err))
		return err
	}
	defer tx.Rollback()

	startExec := time.Now()
	_, err = tx.ExecContext(ctx, `UPDATE tasks SET title = ?, description = ?, status = ?, assignee_id = ?, updated_at = NOW() WHERE id = ?`, title, description, status, assigneeID, taskID)
	observeDB("update_task", startExec, err)
	if err != nil {
		return err
	}

	if oldTitle != title {
		if _, err := tx.ExecContext(ctx, `INSERT INTO task_history (task_id, changed_by, field, old_value, new_value) VALUES (?, ?, 'title', ?, ?)`, taskID, changedBy, oldTitle, title); err != nil {
			return err
		}
	}
	if oldDescription != description {
		if _, err := tx.ExecContext(ctx, `INSERT INTO task_history (task_id, changed_by, field, old_value, new_value) VALUES (?, ?, 'description', ?, ?)`, taskID, changedBy, oldDescription, description); err != nil {
			return err
		}
	}
	if oldStatus != status {
		if _, err := tx.ExecContext(ctx, `INSERT INTO task_history (task_id, changed_by, field, old_value, new_value) VALUES (?, ?, 'status', ?, ?)`, taskID, changedBy, oldStatus, status); err != nil {
			return err
		}
	}
	if oldAssignee != assigneeID {
		if _, err := tx.ExecContext(ctx, `INSERT INTO task_history (task_id, changed_by, field, old_value, new_value) VALUES (?, ?, 'assignee_id', ?, ?)`, taskID, changedBy, fmt.Sprintf("%d", oldAssignee), fmt.Sprintf("%d", assigneeID)); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	_ = bumpTeamCacheVersion(ctx, r.redis, teamID)
	return nil
}

func (r *MySQLTaskRepository) GetTaskHistory(ctx context.Context, taskID int64) ([]TaskHistoryEntry, error) {
	start := time.Now()
	rows, err := r.db.QueryContext(ctx, `SELECT id, task_id, changed_by, field, IFNULL(old_value,''), IFNULL(new_value,''), created_at FROM task_history WHERE task_id = ? ORDER BY created_at DESC`, taskID)
	observeDB("select_task_history", start, err)
	if err != nil {
		observability.Logger.Error("failed to query task history", zap.String("request_id", observability.RequestIDFromContext(ctx)), zap.Int64("task_id", taskID), zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	res := make([]TaskHistoryEntry, 0)
	for rows.Next() {
		var h TaskHistoryEntry
		if err := rows.Scan(&h.ID, &h.TaskID, &h.ChangedBy, &h.Field, &h.OldValue, &h.NewValue, &h.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, h)
	}
	return res, rows.Err()
}

func (r *MySQLTaskRepository) TeamStatsDoneLast7Days(ctx context.Context) ([]TeamDoneStats, error) {
	start := time.Now()
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name,
		       COUNT(DISTINCT tm.user_id) AS members_count,
		       COUNT(DISTINCT CASE WHEN tk.status='done' AND tk.updated_at >= NOW() - INTERVAL 7 DAY THEN tk.id END) AS done_tasks_last_7_days
		FROM teams t
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks tk ON tk.team_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.id`)
	observeDB("report_team_done_7d", start, err)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make([]TeamDoneStats, 0)
	for rows.Next() {
		var s TeamDoneStats
		if err := rows.Scan(&s.TeamID, &s.TeamName, &s.MembersCount, &s.DoneTasksLast7Day); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *MySQLTaskRepository) TopCreatorsMonthly(ctx context.Context) ([]TeamTopCreator, error) {
	start := time.Now()
	rows, err := r.db.QueryContext(ctx, `
		SELECT team_id, team_name, user_id, user_email, tasks_count, team_rank
		FROM (
			SELECT t.id AS team_id,
			       t.name AS team_name,
			       u.id AS user_id,
			       u.email AS user_email,
			       COUNT(*) AS tasks_count,
			       ROW_NUMBER() OVER (PARTITION BY t.id ORDER BY COUNT(*) DESC) AS team_rank
			FROM tasks tk
			JOIN teams t ON t.id = tk.team_id
			JOIN users u ON u.id = tk.created_by
			WHERE tk.created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)
			GROUP BY t.id, t.name, u.id, u.email
		) ranked
		WHERE team_rank <= 3
		ORDER BY team_id, team_rank`)
	observeDB("report_top_creators_month", start, err)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make([]TeamTopCreator, 0)
	for rows.Next() {
		var c TeamTopCreator
		if err := rows.Scan(&c.TeamID, &c.TeamName, &c.UserID, &c.UserEmail, &c.TasksCount, &c.TeamRankPos); err != nil {
			return nil, err
		}
		res = append(res, c)
	}
	return res, rows.Err()
}

func (r *MySQLTaskRepository) FindAssigneeNotInTeam(ctx context.Context) ([]TaskIntegrityIssue, error) {
	start := time.Now()
	rows, err := r.db.QueryContext(ctx, `
		SELECT tk.id, tk.title, tk.team_id, tk.assignee_id, COALESCE(u.email, '') AS assignee_ref
		FROM tasks tk
		LEFT JOIN team_members tm ON tm.team_id = tk.team_id AND tm.user_id = tk.assignee_id
		LEFT JOIN users u ON u.id = tk.assignee_id
		WHERE tm.user_id IS NULL
		ORDER BY tk.id`)
	observeDB("report_assignee_not_in_team", start, err)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make([]TaskIntegrityIssue, 0)
	for rows.Next() {
		var i TaskIntegrityIssue
		if err := rows.Scan(&i.TaskID, &i.TaskTitle, &i.TeamID, &i.AssigneeID, &i.AssigneeRef); err != nil {
			return nil, err
		}
		res = append(res, i)
	}
	return res, rows.Err()
}
