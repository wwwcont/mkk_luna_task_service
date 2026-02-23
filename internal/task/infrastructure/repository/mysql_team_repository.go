package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"task-service/internal/task/domain"
)

type TeamMember struct {
	UserID int64  `json:"user_id"`
	TeamID int64  `json:"team_id"`
	Role   string `json:"role"`
}

type TeamSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type MySQLTeamRepository struct {
	db *sql.DB
}

func NewMySQLTeamRepository(db *sql.DB) *MySQLTeamRepository {
	return &MySQLTeamRepository{db: db}
}

func (r *MySQLTeamRepository) IsMember(ctx context.Context, teamID, userID int64) (bool, error) {
	query := `
		SELECT COUNT(1)
		FROM team_members
		WHERE team_id = ? AND user_id = ?
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, teamID, userID).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *MySQLTeamRepository) MemberRole(ctx context.Context, teamID, userID int64) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx, `SELECT role FROM team_members WHERE team_id = ? AND user_id = ?`, teamID, userID).Scan(&role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("not team member")
		}
		return "", err
	}
	return role, nil
}

func (r *MySQLTeamRepository) Save(ctx context.Context, team *domain.Team) error {
	query := `
		INSERT INTO teams (name, created_by)
		VALUES (?, ?)
	`

	res, err := r.db.ExecContext(ctx, query, team.Name(), team.CreatedBy())
	if err != nil {
		return err
	}

	teamID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `INSERT INTO team_members (user_id, team_id, role) VALUES (?, ?, 'owner')`, team.CreatedBy(), teamID)
	return err
}

func (r *MySQLTeamRepository) ListByUser(ctx context.Context, userID int64) ([]TeamSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, tm.role
		FROM team_members tm
		JOIN teams t ON t.id = tm.team_id
		WHERE tm.user_id = ?
		ORDER BY t.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := make([]TeamSummary, 0)
	for rows.Next() {
		var t TeamSummary
		if err := rows.Scan(&t.ID, &t.Name, &t.Role); err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}

	return teams, rows.Err()
}

func (r *MySQLTeamRepository) InviteMember(ctx context.Context, teamID, inviterID, userID int64, role string) error {
	if role == "" {
		role = "member"
	}

	if role != "member" && role != "admin" {
		return errors.New("invalid role")
	}

	var inviterRole string
	err := r.db.QueryRowContext(ctx, `SELECT role FROM team_members WHERE team_id = ? AND user_id = ?`, teamID, inviterID).Scan(&inviterRole)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("inviter is not a team member")
		}
		return err
	}

	if inviterRole != "owner" && inviterRole != "admin" {
		return errors.New("permission denied")
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO team_members (user_id, team_id, role)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE role = VALUES(role)
	`, userID, teamID, role)

	return err
}
