package domain

import (
	"encoding/json"
	"time"
)

type Comment struct {
	id        int64
	taskID    int64
	userID    int64
	text      string
	createdAt time.Time
}

type commentJSON struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    int64     `json:"user_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func NewComment(taskID, userID int64, text string) (*Comment, error) {
	if text == "" {
		return nil, ErrEmptyComment
	}

	return &Comment{
		taskID:    taskID,
		userID:    userID,
		text:      text,
		createdAt: time.Now(),
	}, nil
}

func (c *Comment) MarshalJSON() ([]byte, error) {
	return json.Marshal(commentJSON{
		ID:        c.id,
		TaskID:    c.taskID,
		UserID:    c.userID,
		Text:      c.text,
		CreatedAt: c.createdAt,
	})
}

func (c *Comment) UnmarshalJSON(data []byte) error {
	var dto commentJSON
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}

	c.id = dto.ID
	c.taskID = dto.TaskID
	c.userID = dto.UserID
	c.text = dto.Text
	c.createdAt = dto.CreatedAt
	return nil
}

func (c *Comment) ID() int64            { return c.id }
func (c *Comment) TaskID() int64        { return c.taskID }
func (c *Comment) UserID() int64        { return c.userID }
func (c *Comment) Text() string         { return c.text }
func (c *Comment) CreatedAt() time.Time { return c.createdAt }

func (c *Comment) Restore(id, taskID, userID int64, text string, createdAt time.Time) {
	c.id = id
	c.taskID = taskID
	c.userID = userID
	c.text = text
	c.createdAt = createdAt
}
