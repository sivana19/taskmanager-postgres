// Package mocks holds hand-written fakes used only in tests.
//
// This is intentionally NOT using a mocking framework. A fake that
// implements the real interface with an in-memory map is easier to read,
// easier to debug, and teaches you more about interfaces than a generated
// mock does. Reach for a framework like testify/mock or gomock later once
// you feel the pain of writing these by hand on a bigger project.
package mocks

import (
	"context"
	"sync"

	"github.com/sivana19/taskmanager-postgres/internal/domain"
)

type FakeTaskRepository struct {
	mu     sync.Mutex
	tasks  map[int64]*domain.Task
	nextID int64

	// Force* fields let a test inject a specific error to exercise
	// error-handling paths in the usecase layer without needing a real DB.
	ForceCreateErr error
	ForceGetErr    error
	ForceUpdateErr error
	ForceDeleteErr error
}

func NewFakeTaskRepository() *FakeTaskRepository {
	return &FakeTaskRepository{
		tasks:  make(map[int64]*domain.Task),
		nextID: 1,
	}
}

func (f *FakeTaskRepository) Create(_ context.Context, t *domain.Task) error {
	if f.ForceCreateErr != nil {
		return f.ForceCreateErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	t.ID = f.nextID
	f.nextID++
	cp := *t
	f.tasks[t.ID] = &cp
	return nil
}

func (f *FakeTaskRepository) GetByID(_ context.Context, id int64) (*domain.Task, error) {
	if f.ForceGetErr != nil {
		return nil, f.ForceGetErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return nil, domain.ErrTaskNotFound
	}
	cp := *t
	return &cp, nil
}

func (f *FakeTaskRepository) ListByUser(_ context.Context, userID int64) ([]*domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*domain.Task
	for _, t := range f.tasks {
		if t.UserID == userID {
			cp := *t
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (f *FakeTaskRepository) Update(_ context.Context, t *domain.Task) error {
	if f.ForceUpdateErr != nil {
		return f.ForceUpdateErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tasks[t.ID]; !ok {
		return domain.ErrTaskNotFound
	}
	cp := *t
	f.tasks[t.ID] = &cp
	return nil
}

func (f *FakeTaskRepository) Delete(_ context.Context, id int64) error {
	if f.ForceDeleteErr != nil {
		return f.ForceDeleteErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tasks[id]; !ok {
		return domain.ErrTaskNotFound
	}
	delete(f.tasks, id)
	return nil
}
