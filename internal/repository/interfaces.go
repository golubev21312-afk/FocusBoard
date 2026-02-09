package repository

import (
	"context"
	"errors"
	"time"

	"focusboard/internal/models"
)

// ErrNotFound возвращается репозиторием, когда запись не найдена.
var ErrNotFound = errors.New("not found")

// TaskFilter описывает параметры выборки задач.
type TaskFilter struct {
	UserID    string // обязательно — изоляция по владельцу
	ProjectID string // пусто = все проекты пользователя
	Status    string // пусто = все статусы
	Priority  string // пусто = все приоритеты
	Limit     int
	Offset    int
}

type TimeLogRepository interface {
	Create(ctx context.Context, taskID string, startTime time.Time) (*models.TimeLog, error)
	GetByTaskID(ctx context.Context, taskID string) ([]*models.TimeLog, error)
	GetActiveByTaskID(ctx context.Context, taskID string) (*models.TimeLog, error)
	UpdateEndTime(ctx context.Context, id string, endTime time.Time, durationMinutes int) (*models.TimeLog, error)
}

type TaskRepository interface {
	Create(ctx context.Context, projectID, title, description, status, priority string, estimatedMinutes *int, dueDate *time.Time) (*models.Task, error)
	GetByID(ctx context.Context, id string) (*models.Task, error)
	Update(ctx context.Context, task *models.Task) (*models.Task, error)
	Delete(ctx context.Context, id string) error
	GetAll(ctx context.Context, filter TaskFilter) ([]*models.Task, error)
}

type ProjectRepository interface {
	Create(ctx context.Context, userID, name, color string) (*models.Project, error)
	GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]*models.Project, error)
	GetByID(ctx context.Context, id string) (*models.Project, error)
	Update(ctx context.Context, project *models.Project) (*models.Project, error)
	Delete(ctx context.Context, id string) error
}

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID, token string, expiresAt time.Time) (*models.RefreshToken, error)
	GetByToken(ctx context.Context, token string) (*models.RefreshToken, error)
	DeleteByToken(ctx context.Context, token string) error
	DeleteByUserID(ctx context.Context, userID string) error
}
