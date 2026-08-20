package domain

import (
	"context"
	"errors"
	"time"
)

// Status is a restricted set of valid task states.
type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidTask  = errors.New("invalid task")
)

// Task is the core business entity. It has zero knowledge of HTTP or SQL -
// that's the whole point of clean architecture: this struct doesn't import
// net/http or database/sql anywhere.
type Task struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate applies business rules that are true regardless of where the
// Task came from (HTTP body, CLI flag, test fixture, etc).
func (t *Task) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	switch t.Status {
	case StatusPending, StatusInProgress, StatusDone:
	case "":
		t.Status = StatusPending
	default:
		return errors.New("invalid status")
	}
	return nil
}

// TaskRepository is the port (interface) the usecase layer depends on.
// The postgres implementation lives in internal/repository/postgres and
// satisfies this interface - the usecase layer never imports pgx or
// database/sql directly, which is what makes it testable with a fake.
type TaskRepository interface {
	Create(ctx context.Context, t *Task) error
	GetByID(ctx context.Context, id int64) (*Task, error)
	ListByUser(ctx context.Context, userID int64) ([]*Task, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id int64) error
}
