//go:build integration

package repository

import (
	"context"
	"testing"
)

func TestMySQLTaskRepository_TeamStatsDoneLast7Days(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()
	ctx := context.Background()

	repo := NewMySQLTaskRepository(db, nil)
	stats, err := repo.TeamStatsDoneLast7Days(ctx)
	if err != nil {
		t.Fatalf("stats err: %v", err)
	}
	if len(stats) == 0 {
		t.Fatalf("expected non-empty stats")
	}
	if stats[0].MembersCount != 3 || stats[0].DoneTasksLast7Day != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestMySQLTaskRepository_TopCreatorsMonthly(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	repo := NewMySQLTaskRepository(db, nil)
	ctx := context.Background()

	stats, err := repo.TopCreatorsMonthly(ctx)
	if err != nil {
		t.Fatalf("top creators err: %v", err)
	}
	if len(stats) == 0 {
		t.Fatalf("expected non-empty top creators report")
	}

	for _, item := range stats {
		if item.TeamRankPos < 1 || item.TeamRankPos > 3 {
			t.Fatalf("unexpected rank value: %+v", item)
		}
		if item.TasksCount <= 0 {
			t.Fatalf("expected positive tasks_count: %+v", item)
		}
	}
}

func TestMySQLTaskRepository_FindAssigneeNotInTeam(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	repo := NewMySQLTaskRepository(db, nil)
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `INSERT INTO users (id, email, password_hash) VALUES (4, 'outsider@example.com', 'x')`)
	if err != nil {
		t.Fatalf("insert outsider user: %v", err)
	}

	_, err = db.ExecContext(ctx, `INSERT INTO tasks (title, description, status, team_id, assignee_id, created_by) VALUES ('invalid assignee', 'not in team', 'todo', 1, 4, 1)`)
	if err != nil {
		t.Fatalf("insert task with assignee outside team: %v", err)
	}

	issues, err := repo.FindAssigneeNotInTeam(ctx)
	if err != nil {
		t.Fatalf("integrity report err: %v", err)
	}
	if len(issues) == 0 {
		t.Fatalf("expected at least one assignee-not-in-team issue")
	}

	for _, issue := range issues {
		if issue.TaskID <= 0 || issue.TeamID <= 0 || issue.AssigneeID <= 0 {
			t.Fatalf("invalid integrity issue row: %+v", issue)
		}
	}
}
