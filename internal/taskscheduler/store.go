package taskscheduler

import (
	"fmt"
	"sync"
)

// TaskStore defines the persistence interface for task records.
//
// TODO: Implement a PostgreSQL-backed store (e.g. PgTaskStore) using
// database/sql to replace MemoryTaskStore in production.
type TaskStore interface {
	Create(task *Task) error
	GetByID(id string) (*Task, error)
	List(filterStatus, filterAgentID string) ([]*Task, error)
	Update(task *Task) error
	Delete(id string) error
	ListByAgent(agentID string) ([]*Task, error)
	ListByStatus(status TaskStatus) ([]*Task, error)
}

// MemoryTaskStore is an in-memory implementation of TaskStore backed by a
// map protected with a read-write mutex. Suitable for development and testing.
type MemoryTaskStore struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

// NewMemoryTaskStore creates an empty in-memory store.
func NewMemoryTaskStore() *MemoryTaskStore {
	return &MemoryTaskStore{
		tasks: make(map[string]*Task),
	}
}

func (s *MemoryTaskStore) Create(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; exists {
		return fmt.Errorf("task with id %q already exists", task.ID)
	}
	stored := *task
	s.tasks[task.ID] = &stored
	return nil
}

func (s *MemoryTaskStore) GetByID(id string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, fmt.Errorf("task %q not found", id)
	}
	copy := *task
	return &copy, nil
}

func (s *MemoryTaskStore) List(filterStatus, filterAgentID string) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if filterStatus != "" && string(task.Status) != filterStatus {
			continue
		}
		if filterAgentID != "" && task.AssignedAgentID != filterAgentID {
			continue
		}
		copy := *task
		result = append(result, &copy)
	}
	return result, nil
}

func (s *MemoryTaskStore) Update(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; !exists {
		return fmt.Errorf("task %q not found", task.ID)
	}
	stored := *task
	s.tasks[task.ID] = &stored
	return nil
}

func (s *MemoryTaskStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return fmt.Errorf("task %q not found", id)
	}
	delete(s.tasks, id)
	return nil
}

func (s *MemoryTaskStore) ListByAgent(agentID string) ([]*Task, error) {
	return s.List("", agentID)
}

func (s *MemoryTaskStore) ListByStatus(status TaskStatus) ([]*Task, error) {
	return s.List(string(status), "")
}
