package repository

import (
	"context"
	"errors"
	"fmt"

	"focusboard/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type projectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, userID, name, color string) (*models.Project, error) {
	p := &models.Project{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO projects (user_id, name, color)
		 VALUES ($1, $2, $3)
		 RETURNING id, user_id, name, color, is_archived, created_at`,
		userID, name, color,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Color, &p.IsArchived, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("projectRepository.Create: %w", err)
	}
	return p, nil
}

func (r *projectRepository) GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]*models.Project, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, color, is_archived, created_at
		 FROM projects
		 WHERE user_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("projectRepository.GetAllByUserID: %w", err)
	}
	defer rows.Close()

	var projects []*models.Project
	for rows.Next() {
		p := &models.Project{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Color, &p.IsArchived, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("projectRepository.GetAllByUserID scan: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("projectRepository.GetAllByUserID rows: %w", err)
	}
	return projects, nil
}

func (r *projectRepository) GetByID(ctx context.Context, id string) (*models.Project, error) {
	p := &models.Project{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, color, is_archived, created_at
		 FROM projects WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Color, &p.IsArchived, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("projectRepository.GetByID: %w", err)
	}
	return p, nil
}

func (r *projectRepository) Update(ctx context.Context, project *models.Project) (*models.Project, error) {
	p := &models.Project{}
	err := r.db.QueryRow(ctx,
		`UPDATE projects
		 SET name = $1, color = $2, is_archived = $3
		 WHERE id = $4
		 RETURNING id, user_id, name, color, is_archived, created_at`,
		project.Name, project.Color, project.IsArchived, project.ID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Color, &p.IsArchived, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("projectRepository.Update: %w", err)
	}
	return p, nil
}

func (r *projectRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("projectRepository.Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
