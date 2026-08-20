package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/sivana19/taskmanager-postgres/internal/domain"
)

var ErrForbidden = errors.New("forbidden: not your task")

// TaskUsecase depends only on the domain.TaskRepository *interface*, not
// on the postgres package. In tests you inject mocks.FakeTaskRepository;
// in main.go you inject the real postgres implementation. Same code path
// either way.
type TaskUsecase struct {
	repo domain.TaskRepository
}

func NewTaskUsecase(repo domain.TaskRepository) *TaskUsecase {
	return &TaskUsecase{repo: repo}
}

func (uc *TaskUsecase) Create(ctx context.Context, userID int64, title, description string) (*domain.Task, error) {
	t := &domain.Task{
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      domain.StatusPending,
	}
	if err := t.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidTask, err)
	}
	if err := uc.repo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

func (uc *TaskUsecase) Get(ctx context.Context, id, requestingUserID int64) (*domain.Task, error) {
	t, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.UserID != requestingUserID {
		return nil, ErrForbidden
	}
	return t, nil
}

func (uc *TaskUsecase) List(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return uc.repo.ListByUser(ctx, userID)
}

func (uc *TaskUsecase) Update(ctx context.Context, id, requestingUserID int64, title, description string, status domain.Status) (*domain.Task, error) {
	existing, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.UserID != requestingUserID {
		return nil, ErrForbidden
	}

	existing.Title = title
	existing.Description = description
	existing.Status = status
	if err := existing.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidTask, err)
	}

	if err := uc.repo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return existing, nil
}

func (uc *TaskUsecase) Delete(ctx context.Context, id, requestingUserID int64) error {
	existing, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.UserID != requestingUserID {
		return ErrForbidden
	}
	return uc.repo.Delete(ctx, id)
}
