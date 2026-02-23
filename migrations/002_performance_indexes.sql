ALTER TABLE tasks
    ADD INDEX idx_tasks_team_updated_status (team_id, updated_at, status),
    ADD INDEX idx_tasks_team_created_by_created_at (team_id, created_by, created_at),
    ADD INDEX idx_tasks_team_assignee (team_id, assignee_id);

ALTER TABLE task_history
    ADD INDEX idx_task_history_task_created_at (task_id, created_at);
