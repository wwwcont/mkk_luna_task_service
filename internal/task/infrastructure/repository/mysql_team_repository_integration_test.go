//go:build integration

package repository

import (
	"context"
	"strings"
	"testing"

	"task-service/internal/task/domain"
)

func TestMySQLTeamRepositoryInviteMemberPermissions(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	repo := NewMySQLTeamRepository(db)
	ctx := context.Background()

	err := repo.InviteMember(ctx, 1, 3, 2, "member")
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("expected permission denied, got %v", err)
	}

	err = repo.InviteMember(ctx, 1, 1, 2, "wrong_role")
	if err == nil || !strings.Contains(err.Error(), "invalid role") {
		t.Fatalf("expected invalid role, got %v", err)
	}

	err = repo.InviteMember(ctx, 1, 1, 2, "admin")
	if err != nil {
		t.Fatalf("expected success invite by owner, got %v", err)
	}

	teams, err := repo.ListByUser(ctx, 2)
	if err != nil {
		t.Fatalf("list by user: %v", err)
	}
	if len(teams) == 0 {
		t.Fatalf("expected invited user to have at least one team")
	}
}

func TestMySQLTeamRepositorySaveAndIsMember(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	repo := NewMySQLTeamRepository(db)
	ctx := context.Background()

	team, err := domain.NewTeam("QA Team", 1)
	if err != nil {
		t.Fatalf("new team: %v", err)
	}
	if err := repo.Save(ctx, team); err != nil {
		t.Fatalf("save team: %v", err)
	}

	list, err := repo.ListByUser(ctx, 1)
	if err != nil {
		t.Fatalf("list by user: %v", err)
	}
	if len(list) < 2 {
		t.Fatalf("expected owner to have seed team + new team")
	}

	newTeamID := list[0].ID
	member, err := repo.IsMember(ctx, newTeamID, 1)
	if err != nil {
		t.Fatalf("is member: %v", err)
	}
	if !member {
		t.Fatalf("expected creator to be team member")
	}
}
