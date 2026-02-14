package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"focusboard/internal/models"
	"focusboard/internal/repository"
)

var (
	ErrAlreadyTracking  = errors.New("timer already running for this task")
	ErrNoActiveTracking = errors.New("no active timer for this task")
)

type TimeTrackingService struct {
	timeLogRepo repository.TimeLogRepository
	taskSvc     *TaskService
}

func NewTimeTrackingService(timeLogRepo repository.TimeLogRepository, taskSvc *TaskService) *TimeTrackingService {
	return &TimeTrackingService{timeLogRepo: timeLogRepo, taskSvc: taskSvc}
}

func (s *TimeTrackingService) Start(ctx context.Context, userID, taskID string) (*models.TimeLog, error) {
	// ownership check
	if _, err := s.taskSvc.GetByID(ctx, userID, taskID); err != nil {
		return nil, err
	}

	// запрещаем второй активный лог
	_, err := s.timeLogRepo.GetActiveByTaskID(ctx, taskID)
	if err == nil {
		return nil, ErrAlreadyTracking
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check active log: %w", err)
	}

	return s.timeLogRepo.Create(ctx, taskID, time.Now())
}

func (s *TimeTrackingService) Stop(ctx context.Context, userID, taskID string) (*models.TimeLog, error) {
	// ownership check
	if _, err := s.taskSvc.GetByID(ctx, userID, taskID); err != nil {
		return nil, err
	}

	log, err := s.timeLogRepo.GetActiveByTaskID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNoActiveTracking
		}
		return nil, fmt.Errorf("get active log: %w", err)
	}

	endTime := time.Now()
	duration := int(endTime.Sub(log.StartTime).Minutes())
	if duration < 1 {
		duration = 1
	}

	return s.timeLogRepo.UpdateEndTime(ctx, log.ID, endTime, duration)
}

func (s *TimeTrackingService) GetLogs(ctx context.Context, userID, taskID string) ([]*models.TimeLog, error) {
	// ownership check
	if _, err := s.taskSvc.GetByID(ctx, userID, taskID); err != nil {
		return nil, err
	}

	logs, err := s.timeLogRepo.GetByTaskID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("get logs: %w", err)
	}
	return logs, nil
}
