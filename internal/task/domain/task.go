package domain

import (
	"encoding/json"
	"time"
)

type Task struct {
	id          int64
	title       string
	description string
	status      Status
	teamID      int64
	assigneeID  int64
	createdAt   time.Time
	updatedAt   time.Time
	createdBy   int64
}

type taskJSON struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	TeamID      int64     `json:"team_id"`
	AssigneeID  int64     `json:"assignee_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedBy   int64     `json:"created_by"`
}

func NewTask(title string, description string, teamID, assigneeID, createdBy int64) (*Task, error) {
	if title == "" {
		return nil, ErrInvalidTitle
	}

	now := time.Now()

	return &Task{
		title:       title,
		description: description,
		status:      StatusTodo,
		teamID:      teamID,
		assigneeID:  assigneeID,
		createdAt:   now,
		updatedAt:   now,
		createdBy:   createdBy,
	}, nil
}

func (t *Task) MarshalJSON() ([]byte, error) {
	return json.Marshal(taskJSON{
		ID:          t.id,
		Title:       t.title,
		Description: t.description,
		Status:      t.status,
		TeamID:      t.teamID,
		AssigneeID:  t.assigneeID,
		CreatedAt:   t.createdAt,
		UpdatedAt:   t.updatedAt,
		CreatedBy:   t.createdBy,
	})
}

func (t *Task) UnmarshalJSON(data []byte) error {
	var dto taskJSON
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}

	t.id = dto.ID
	t.title = dto.Title
	t.description = dto.Description
	t.status = dto.Status
	t.teamID = dto.TeamID
	t.assigneeID = dto.AssigneeID
	t.createdAt = dto.CreatedAt
	t.updatedAt = dto.UpdatedAt
	t.createdBy = dto.CreatedBy
	return nil
}

func (t *Task) ChangeStatus(status Status) error {
	if !status.IsValid() {
		return ErrInvalidStatus
	}
	if t.status == StatusDone {
		return ErrTaskAlreadyCompleted
	}

	t.status = status
	t.updatedAt = time.Now()
	return nil
}

func (t *Task) Assign(userID int64) {
	t.assigneeID = userID
	t.updatedAt = time.Now()
}

func (t *Task) Restore(
	id int64,
	status Status,
	createdAt time.Time,
	updatedAt time.Time,
) {
	t.id = id
	t.status = status
	t.createdAt = createdAt
	t.updatedAt = updatedAt
}

func (t *Task) ID() int64            { return t.id }
func (t *Task) Title() string        { return t.title }
func (t *Task) Description() string  { return t.description }
func (t *Task) Status() Status       { return t.status }
func (t *Task) TeamID() int64        { return t.teamID }
func (t *Task) AssigneeID() int64    { return t.assigneeID }
func (t *Task) CreatedBy() int64     { return t.createdBy }
func (t *Task) CreatedAt() time.Time { return t.createdAt }
func (t *Task) UpdatedAt() time.Time { return t.updatedAt }
