package domain

import "errors"

var (
	ErrInvalidTitle         = errors.New("invalid task title")
	ErrTaskAlreadyCompleted = errors.New("task already completed")
	ErrUserNotInTeam        = errors.New("user is not a member of the team")
	ErrInvalidStatus        = errors.New("invalid task status")
	ErrEmptyComment         = errors.New("comment text cannot be empty")
)
