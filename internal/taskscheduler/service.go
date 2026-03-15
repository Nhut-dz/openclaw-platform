// Package taskscheduler contains the core logic for the Task Scheduler service.
//
// It handles task creation, assignment to agents, status transitions,
// completion tracking, and priority-based scheduling.
package taskscheduler

import (
	"crypto/rand"
	"fmt"
	"time"
)

// TaskSchedulerService orchestrates task lifecycle operations.
type TaskSchedulerService struct {
	store TaskStore
}

// NewTaskSchedulerService creates a service backed by the given store.
func NewTaskSchedulerService(store TaskStore) *TaskSchedulerService {
	return &TaskSchedulerService{store: store}
}

// CreateTask validates the request, creates a new task, and persists it.
func (s *TaskSchedulerService) CreateTask(req CreateTaskRequest) (*Task, error) {
	if req.Title == "" {
		return nil, fmt.Errorf("task title is required")
	}
	if req.Priority == "" {
		req.Priority = string(TaskPriorityMedium)
	}
	if !ValidTaskPriority(req.Priority) {
		return nil, fmt.Errorf("invalid task priority %q: must be one of low, medium, high, critical", req.Priority)
	}

	now := time.Now().UTC()
	task := &Task{
		ID:          generateID(),
		Title:       req.Title,
		Description: req.Description,
		Status:      TaskStatusPending,
		Priority:    TaskPriority(req.Priority),
		CreatedBy:   req.CreatedBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.store.Create(task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	return task, nil
}

// GetTask retrieves a single task by ID.
func (s *TaskSchedulerService) GetTask(id string) (*Task, error) {
	if id == "" {
		return nil, fmt.Errorf("task id is required")
	}
	return s.store.GetByID(id)
}

// ListTasks returns tasks optionally filtered by status and/or agent ID.
func (s *TaskSchedulerService) ListTasks(filterStatus, filterAgentID string) ([]*Task, error) {
	if filterStatus != "" && !ValidTaskStatus(filterStatus) {
		return nil, fmt.Errorf("invalid status filter %q", filterStatus)
	}
	return s.store.List(filterStatus, filterAgentID)
}

// UpdateTask applies partial updates to an existing task.
func (s *TaskSchedulerService) UpdateTask(id string, req UpdateTaskRequest) (*Task, error) {
	task, err := s.store.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		if *req.Title == "" {
			return nil, fmt.Errorf("task title cannot be empty")
		}
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Priority != nil {
		if !ValidTaskPriority(*req.Priority) {
			return nil, fmt.Errorf("invalid task priority %q", *req.Priority)
		}
		task.Priority = TaskPriority(*req.Priority)
	}

	task.UpdatedAt = time.Now().UTC()

	if err := s.store.Update(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	return task, nil
}

// DeleteTask removes a task by ID.
func (s *TaskSchedulerService) DeleteTask(id string) error {
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	return s.store.Delete(id)
}

// AssignTask assigns a task to a specific agent. The task must be in pending
// status to be assigned.
func (s *TaskSchedulerService) AssignTask(taskID, agentID string) (*Task, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task id is required")
	}
	if agentID == "" {
		return nil, fmt.Errorf("agent id is required")
	}

	task, err := s.store.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.Status != TaskStatusPending {
		return nil, fmt.Errorf("task %q cannot be assigned: current status is %q, must be %q",
			taskID, task.Status, TaskStatusPending)
	}

	now := time.Now().UTC()
	task.AssignedAgentID = agentID
	task.Status = TaskStatusAssigned
	task.StartedAt = &now
	task.UpdatedAt = now

	if err := s.store.Update(task); err != nil {
		return nil, fmt.Errorf("failed to assign task: %w", err)
	}
	return task, nil
}

// CompleteTask marks a task as completed with the given result. The task must
// be in assigned or running status.
func (s *TaskSchedulerService) CompleteTask(taskID, result string) (*Task, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task id is required")
	}

	task, err := s.store.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.Status != TaskStatusAssigned && task.Status != TaskStatusRunning {
		return nil, fmt.Errorf("task %q cannot be completed: current status is %q, must be %q or %q",
			taskID, task.Status, TaskStatusAssigned, TaskStatusRunning)
	}

	now := time.Now().UTC()
	task.Status = TaskStatusCompleted
	task.Result = result
	task.CompletedAt = &now
	task.UpdatedAt = now

	if err := s.store.Update(task); err != nil {
		return nil, fmt.Errorf("failed to complete task: %w", err)
	}
	return task, nil
}

// FailTask marks a task as failed with the given error message. The task must
// be in assigned or running status.
func (s *TaskSchedulerService) FailTask(taskID, errMsg string) (*Task, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task id is required")
	}

	task, err := s.store.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.Status != TaskStatusAssigned && task.Status != TaskStatusRunning {
		return nil, fmt.Errorf("task %q cannot be failed: current status is %q, must be %q or %q",
			taskID, task.Status, TaskStatusAssigned, TaskStatusRunning)
	}

	now := time.Now().UTC()
	task.Status = TaskStatusFailed
	task.Error = errMsg
	task.CompletedAt = &now
	task.UpdatedAt = now

	if err := s.store.Update(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	return task, nil
}

// CancelTask marks a task as cancelled. The task must not already be
// completed, failed, or cancelled.
func (s *TaskSchedulerService) CancelTask(taskID string) (*Task, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task id is required")
	}

	task, err := s.store.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.Status == TaskStatusCompleted || task.Status == TaskStatusFailed || task.Status == TaskStatusCancelled {
		return nil, fmt.Errorf("task %q cannot be cancelled: current status is %q",
			taskID, task.Status)
	}

	now := time.Now().UTC()
	task.Status = TaskStatusCancelled
	task.CompletedAt = &now
	task.UpdatedAt = now

	if err := s.store.Update(task); err != nil {
		return nil, fmt.Errorf("failed to cancel task: %w", err)
	}
	return task, nil
}

// generateID produces a random hex string suitable for task identifiers.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
