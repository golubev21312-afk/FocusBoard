package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"focusboard/internal/models"
	"focusboard/internal/repository"
)

var ErrTaskNotFound = errors.New("task not found")

type UpdateTaskInput struct {
	Title            *string    `json:"title"`
	Description      *string    `json:"description"`
	Status           *string    `json:"status"`
	Priority         *string    `json:"priority"`
	EstimatedMinutes *int       `json:"estimated_minutes"`
	DueDate          *time.Time `json:"due_date"`
}

type TaskService struct {
	taskRepo    repository.TaskRepository
	projectRepo repository.ProjectRepository
}

func NewTaskService(taskRepo repository.TaskRepository, projectRepo repository.ProjectRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo, projectRepo: projectRepo}
}

// checkProjectOwner проверяет, что проект существует и принадлежит пользователю.
func (s *TaskService) checkProjectOwner(ctx context.Context, userID, projectID string) error {
	p, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("get project: %w", err)
	}
	if p.UserID != userID {
		return ErrForbidden
	}
	return nil
}

// checkTaskOwner получает задачу и проверяет, что её проект принадлежит пользователю.
func (s *TaskService) checkTaskOwner(ctx context.Context, userID, taskID string) (*models.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("get task: %w", err)
	}
	if err := s.checkProjectOwner(ctx, userID, task.ProjectID); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Create(
	ctx context.Context,
	userID, projectID, title, description, status, priority string,
	estimatedMinutes *int,
	dueDate *time.Time,
) (*models.Task, error) {
	if err := s.checkProjectOwner(ctx, userID, projectID); err != nil {
		return nil, err
	}

	if status == "" {
		status = "backlog"
	}
	if priority == "" {
		priority = "medium"
	}

	task, err := s.taskRepo.Create(ctx, projectID, title, description, status, priority, estimatedMinutes, dueDate)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return task, nil
}

func (s *TaskService) GetAll(ctx context.Context, userID string, filter repository.TaskFilter) ([]*models.Task, error) {
	if filter.ProjectID != "" {
		if err := s.checkProjectOwner(ctx, userID, filter.ProjectID); err != nil {
			return nil, err
		}
	}
	filter.UserID = userID
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	return s.taskRepo.GetAll(ctx, filter)
}

func (s *TaskService) GetByID(ctx context.Context, userID, taskID string) (*models.Task, error) {
	return s.checkTaskOwner(ctx, userID, taskID)
}

func (s *TaskService) Update(ctx context.Context, userID, taskID string, input UpdateTaskInput) (*models.Task, error) {
	task, err := s.checkTaskOwner(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	if input.EstimatedMinutes != nil {
		task.EstimatedMinutes = input.EstimatedMinutes
	}
	if input.DueDate != nil {
		task.DueDate = input.DueDate
	}

	// Статус: автоматически управляем completed_at
	if input.Status != nil {
		prev := task.Status
		task.Status = *input.Status
		if task.Status == "done" && prev != "done" {
			now := time.Now()
			task.CompletedAt = &now
		} else if task.Status != "done" && prev == "done" {
			task.CompletedAt = nil
		}
	}

	updated, err := s.taskRepo.Update(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return updated, nil
}

func (s *TaskService) Delete(ctx context.Context, userID, taskID string) error {
	if _, err := s.checkTaskOwner(ctx, userID, taskID); err != nil {
		return err
	}
	if err := s.taskRepo.Delete(ctx, taskID); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}
