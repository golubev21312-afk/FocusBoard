package service

import (
	"context"
	"errors"
	"fmt"

	"focusboard/internal/models"
	"focusboard/internal/repository"
)

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrForbidden       = errors.New("forbidden")
)

type UpdateProjectInput struct {
	Name       *string `json:"name"`
	Color      *string `json:"color"`
	IsArchived *bool   `json:"is_archived"`
}

type ProjectService struct {
	projectRepo repository.ProjectRepository
}

func NewProjectService(projectRepo repository.ProjectRepository) *ProjectService {
	return &ProjectService{projectRepo: projectRepo}
}

func (s *ProjectService) Create(ctx context.Context, userID, name, color string) (*models.Project, error) {
	p, err := s.projectRepo.Create(ctx, userID, name, color)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	return p, nil
}

func (s *ProjectService) GetAll(ctx context.Context, userID string, limit, offset int) ([]*models.Project, error) {
	if limit <= 0 {
		limit = 20
	}
	projects, err := s.projectRepo.GetAllByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get projects: %w", err)
	}
	if projects == nil {
		projects = []*models.Project{}
	}
	return projects, nil
}

func (s *ProjectService) GetByID(ctx context.Context, userID, projectID string) (*models.Project, error) {
	p, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("get project: %w", err)
	}
	if p.UserID != userID {
		return nil, ErrForbidden
	}
	return p, nil
}

func (s *ProjectService) Update(ctx context.Context, userID, projectID string, input UpdateProjectInput) (*models.Project, error) {
	p, err := s.GetByID(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Color != nil {
		p.Color = *input.Color
	}
	if input.IsArchived != nil {
		p.IsArchived = *input.IsArchived
	}

	updated, err := s.projectRepo.Update(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	return updated, nil
}

func (s *ProjectService) Delete(ctx context.Context, userID, projectID string) error {
	if _, err := s.GetByID(ctx, userID, projectID); err != nil {
		return err
	}
	if err := s.projectRepo.Delete(ctx, projectID); err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	return nil
}
