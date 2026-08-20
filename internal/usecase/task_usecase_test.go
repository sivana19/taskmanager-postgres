package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/sivana19/taskmanager-postgres/internal/domain"
	"github.com/sivana19/taskmanager-postgres/internal/repository/mocks"
)

func TestTaskUsecase_Create(t *testing.T) {
	// Table-driven test: each row is one scenario. Add a row, not a new
	// function, when you need to cover another case.
	tests := []struct {
		name        string
		title       string
		description string
		wantErr     error // nil means "no error expected"
	}{
		{
			name:        "valid task",
			title:       "Write QA report",
			description: "Cover the Ethiopost regression suite",
			wantErr:     nil,
		},
		{
			name:        "empty title is rejected",
			title:       "",
			description: "doesn't matter",
			wantErr:     domain.ErrInvalidTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewFakeTaskRepository()
			uc := NewTaskUsecase(repo)

			task, err := uc.Create(context.Background(), 1, tt.title, tt.description)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error wrapping %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if task.ID == 0 {
				t.Error("expected repository to assign an ID")
			}
			if task.Status != domain.StatusPending {
				t.Errorf("expected default status %q, got %q", domain.StatusPending, task.Status)
			}
		})
	}
}

func TestTaskUsecase_Create_RepositoryError(t *testing.T) {
	// This is the case a fake makes trivial and a mocking framework makes
	// verbose: force the repository to fail and check the usecase wraps
	// and propagates the error instead of swallowing it.
	repo := mocks.NewFakeTaskRepository()
	repo.ForceCreateErr = errors.New("connection refused")
	uc := NewTaskUsecase(repo)

	_, err := uc.Create(context.Background(), 1, "Title", "desc")
	if err == nil {
		t.Fatal("expected an error when the repository fails, got nil")
	}
}

func TestTaskUsecase_Get_ForbidsOtherUsersTasks(t *testing.T) {
	repo := mocks.NewFakeTaskRepository()
	uc := NewTaskUsecase(repo)

	created, err := uc.Create(context.Background(), 1, "Private task", "", )
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	// Owner can read it.
	if _, err := uc.Get(context.Background(), created.ID, 1); err != nil {
		t.Errorf("owner should be able to read their task, got err: %v", err)
	}

	// A different user cannot.
	_, err = uc.Get(context.Background(), created.ID, 2)
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden for a different user, got %v", err)
	}
}

func TestTaskUsecase_Get_NotFound(t *testing.T) {
	repo := mocks.NewFakeTaskRepository()
	uc := NewTaskUsecase(repo)

	_, err := uc.Get(context.Background(), 999, 1)
	if !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestTaskUsecase_Update(t *testing.T) {
	repo := mocks.NewFakeTaskRepository()
	uc := NewTaskUsecase(repo)

	created, _ := uc.Create(context.Background(), 1, "Original", "v1")

	updated, err := uc.Update(context.Background(), created.ID, 1, "Updated title", "v2", domain.StatusInProgress)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "Updated title" || updated.Status != domain.StatusInProgress {
		t.Errorf("update did not persist: got %+v", updated)
	}

	// Wrong owner should be forbidden.
	_, err = uc.Update(context.Background(), created.ID, 2, "hijacked", "", domain.StatusDone)
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestTaskUsecase_Delete(t *testing.T) {
	repo := mocks.NewFakeTaskRepository()
	uc := NewTaskUsecase(repo)

	created, _ := uc.Create(context.Background(), 1, "To delete", "")

	if err := uc.Delete(context.Background(), created.ID, 2); !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden for wrong owner, got %v", err)
	}

	if err := uc.Delete(context.Background(), created.ID, 1); err != nil {
		t.Fatalf("unexpected error deleting as owner: %v", err)
	}

	if _, err := uc.Get(context.Background(), created.ID, 1); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("expected task to be gone after delete, got %v", err)
	}
}
