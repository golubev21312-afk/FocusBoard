package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"focusboard/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type timeLogRepository struct {
	db *pgxpool.Pool
}

func NewTimeLogRepository(db *pgxpool.Pool) TimeLogRepository {
	return &timeLogRepository{db: db}
}

func (r *timeLogRepository) Create(ctx context.Context, taskID string, startTime time.Time) (*models.TimeLog, error) {
	tl := &models.TimeLog{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO time_logs (task_id, start_time)
		 VALUES ($1, $2)
		 RETURNING id, task_id, start_time, end_time, duration_minutes`,
		taskID, startTime,
	).Scan(&tl.ID, &tl.TaskID, &tl.StartTime, &tl.EndTime, &tl.DurationMinutes)
	if err != nil {
		return nil, fmt.Errorf("timeLogRepository.Create: %w", err)
	}
	return tl, nil
}

func (r *timeLogRepository) GetByTaskID(ctx context.Context, taskID string) ([]*models.TimeLog, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, task_id, start_time, end_time, duration_minutes
		 FROM time_logs
		 WHERE task_id = $1
		 ORDER BY start_time DESC`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("timeLogRepository.GetByTaskID: %w", err)
	}
	defer rows.Close()

	var logs []*models.TimeLog
	for rows.Next() {
		tl := &models.TimeLog{}
		if err := rows.Scan(&tl.ID, &tl.TaskID, &tl.StartTime, &tl.EndTime, &tl.DurationMinutes); err != nil {
			return nil, fmt.Errorf("timeLogRepository.GetByTaskID scan: %w", err)
		}
		logs = append(logs, tl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("timeLogRepository.GetByTaskID rows: %w", err)
	}
	if logs == nil {
		logs = []*models.TimeLog{}
	}
	return logs, nil
}

func (r *timeLogRepository) GetActiveByTaskID(ctx context.Context, taskID string) (*models.TimeLog, error) {
	tl := &models.TimeLog{}
	err := r.db.QueryRow(ctx,
		`SELECT id, task_id, start_time, end_time, duration_minutes
		 FROM time_logs
		 WHERE task_id = $1 AND end_time IS NULL
		 LIMIT 1`,
		taskID,
	).Scan(&tl.ID, &tl.TaskID, &tl.StartTime, &tl.EndTime, &tl.DurationMinutes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("timeLogRepository.GetActiveByTaskID: %w", err)
	}
	return tl, nil
}

func (r *timeLogRepository) UpdateEndTime(ctx context.Context, id string, endTime time.Time, durationMinutes int) (*models.TimeLog, error) {
	tl := &models.TimeLog{}
	err := r.db.QueryRow(ctx,
		`UPDATE time_logs
		 SET end_time = $1, duration_minutes = $2
		 WHERE id = $3
		 RETURNING id, task_id, start_time, end_time, duration_minutes`,
		endTime, durationMinutes, id,
	).Scan(&tl.ID, &tl.TaskID, &tl.StartTime, &tl.EndTime, &tl.DurationMinutes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("timeLogRepository.UpdateEndTime: %w", err)
	}
	return tl, nil
}
