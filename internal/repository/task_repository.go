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

type taskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(
	ctx context.Context,
	projectID, title, description, status, priority string,
	estimatedMinutes *int,
	dueDate *time.Time,
) (*models.Task, error) {
	t := &models.Task{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO tasks (project_id, title, description, status, priority, estimated_minutes, due_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, project_id, title, description, status, priority,
		           estimated_minutes, due_date, created_at, completed_at`,
		projectID, title, description, status, priority, estimatedMinutes, dueDate,
	).Scan(
		&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.EstimatedMinutes, &t.DueDate, &t.CreatedAt, &t.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("taskRepository.Create: %w", err)
	}
	return t, nil
}

func (r *taskRepository) GetByID(ctx context.Context, id string) (*models.Task, error) {
	t := &models.Task{}
	err := r.db.QueryRow(ctx,
		`SELECT id, project_id, title, description, status, priority,
		        estimated_minutes, due_date, created_at, completed_at
		 FROM tasks WHERE id = $1`,
		id,
	).Scan(
		&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.EstimatedMinutes, &t.DueDate, &t.CreatedAt, &t.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("taskRepository.GetByID: %w", err)
	}
	return t, nil
}

func (r *taskRepository) Update(ctx context.Context, task *models.Task) (*models.Task, error) {
	t := &models.Task{}
	err := r.db.QueryRow(ctx,
		`UPDATE tasks
		 SET title = $1, description = $2, status = $3, priority = $4,
		     estimated_minutes = $5, due_date = $6, completed_at = $7
		 WHERE id = $8
		 RETURNING id, project_id, title, description, status, priority,
		           estimated_minutes, due_date, created_at, completed_at`,
		task.Title, task.Description, task.Status, task.Priority,
		task.EstimatedMinutes, task.DueDate, task.CompletedAt, task.ID,
	).Scan(
		&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.EstimatedMinutes, &t.DueDate, &t.CreatedAt, &t.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("taskRepository.Update: %w", err)
	}
	return t, nil
}

func (r *taskRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("taskRepository.Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskRepository) GetAll(ctx context.Context, filter TaskFilter) ([]*models.Task, error) {
	args := []interface{}{filter.UserID}
	cond := "p.user_id = $1"
	n := 1

	if filter.ProjectID != "" {
		n++
		args = append(args, filter.ProjectID)
		cond += fmt.Sprintf(" AND t.project_id = $%d", n)
	}
	if filter.Status != "" {
		n++
		args = append(args, filter.Status)
		cond += fmt.Sprintf(" AND t.status = $%d", n)
	}
	if filter.Priority != "" {
		n++
		args = append(args, filter.Priority)
		cond += fmt.Sprintf(" AND t.priority = $%d", n)
	}

	n++
	args = append(args, filter.Limit)
	limitN := n
	n++
	args = append(args, filter.Offset)
	offsetN := n

	query := fmt.Sprintf(`
		SELECT t.id, t.project_id, t.title, t.description, t.status, t.priority,
		       t.estimated_minutes, t.due_date, t.created_at, t.completed_at
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		WHERE %s
		ORDER BY t.created_at DESC
		LIMIT $%d OFFSET $%d`,
		cond, limitN, offsetN,
	)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("taskRepository.GetAll: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		t := &models.Task{}
		if err := rows.Scan(
			&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.EstimatedMinutes, &t.DueDate, &t.CreatedAt, &t.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("taskRepository.GetAll scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("taskRepository.GetAll rows: %w", err)
	}
	if tasks == nil {
		tasks = []*models.Task{}
	}
	return tasks, nil
}
