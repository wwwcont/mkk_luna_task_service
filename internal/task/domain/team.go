package domain

import (
	"errors"
	"time"
)

type Team struct {
	id        int64
	name      string
	createdBy int64
	createdAt time.Time
}

func NewTeam(name string, createdBy int64) (*Team, error) {
	if name == "" {
		return nil, errors.New("team name cannot be empty")
	}

	return &Team{
		name:      name,
		createdBy: createdBy,
		createdAt: time.Now(),
	}, nil
}

func (t *Team) ID() int64    { return t.id }
func (t *Team) Name() string { return t.name }
func (t *Team) CreatedBy() int64 {
	return t.createdBy
}
