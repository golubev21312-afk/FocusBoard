package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"focusboard/internal/models"
	"focusboard/internal/repository"
	"focusboard/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── mock ProjectRepository ───────────────────────────────────────────────

type mockProjectRepo struct {
	projects map[string]*models.Project
	nextID   int
}

func newMockProjectRepo() *mockProjectRepo {
	return &mockProjectRepo{projects: make(map[string]*models.Project)}
}

func (m *mockProjectRepo) Create(_ context.Context, userID, name, color string) (*models.Project, error) {
	m.nextID++
	p := &models.Project{
		ID:        fmt.Sprintf("project-%d", m.nextID),
		UserID:    userID,
		Name:      name,
		Color:     color,
		CreatedAt: time.Now(),
	}
	m.projects[p.ID] = p
	return p, nil
}

func (m *mockProjectRepo) GetAllByUserID(_ context.Context, userID string, limit, offset int) ([]*models.Project, error) {
	var result []*models.Project
	for _, p := range m.projects {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	// apply offset/limit
	if offset >= len(result) {
		return []*models.Project{}, nil
	}
	result = result[offset:]
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *mockProjectRepo) GetByID(_ context.Context, id string) (*models.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return p, nil
}

func (m *mockProjectRepo) Update(_ context.Context, project *models.Project) (*models.Project, error) {
	if _, ok := m.projects[project.ID]; !ok {
		return nil, repository.ErrNotFound
	}
	m.projects[project.ID] = project
	return project, nil
}

func (m *mockProjectRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.projects[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.projects, id)
	return nil
}

var _ repository.ProjectRepository = (*mockProjectRepo)(nil)

// ─── helpers ──────────────────────────────────────────────────────────────

func newProjectService() *service.ProjectService {
	return service.NewProjectService(newMockProjectRepo())
}

func ptr[T any](v T) *T { return &v }

// ─── tests ────────────────────────────────────────────────────────────────

func TestProject_Create(t *testing.T) {
	svc := newProjectService()
	p, err := svc.Create(context.Background(), "user-1", "My Project", "#ff0000")
	require.NoError(t, err)
	assert.Equal(t, "My Project", p.Name)
	assert.Equal(t, "#ff0000", p.Color)
	assert.Equal(t, "user-1", p.UserID)
	assert.False(t, p.IsArchived)
}

func TestProject_GetAll(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	svc.Create(ctx, "user-1", "Project A", "")
	svc.Create(ctx, "user-1", "Project B", "")
	svc.Create(ctx, "user-2", "Other", "")

	projects, err := svc.GetAll(ctx, "user-1", 20, 0)
	require.NoError(t, err)
	assert.Len(t, projects, 2)
}

func TestProject_GetAll_EmptyList(t *testing.T) {
	svc := newProjectService()
	projects, err := svc.GetAll(context.Background(), "user-1", 20, 0)
	require.NoError(t, err)
	assert.NotNil(t, projects)
	assert.Len(t, projects, 0)
}

func TestProject_GetAll_Pagination(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		svc.Create(ctx, "user-1", fmt.Sprintf("Project %d", i), "")
	}

	page, err := svc.GetAll(ctx, "user-1", 2, 0)
	require.NoError(t, err)
	assert.Len(t, page, 2)
}

func TestProject_GetByID_Success(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "My Project", "")
	p, err := svc.GetByID(ctx, "user-1", created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, p.ID)
}

func TestProject_GetByID_NotFound(t *testing.T) {
	svc := newProjectService()
	_, err := svc.GetByID(context.Background(), "user-1", "nonexistent")
	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProject_GetByID_WrongOwner(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "My Project", "")
	_, err := svc.GetByID(ctx, "user-2", created.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestProject_Update_Name(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "Old Name", "#aaa")
	updated, err := svc.Update(ctx, "user-1", created.ID, service.UpdateProjectInput{
		Name: ptr("New Name"),
	})
	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.Equal(t, "#aaa", updated.Color) // unchanged
}

func TestProject_Update_Archive(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "Project", "")
	updated, err := svc.Update(ctx, "user-1", created.ID, service.UpdateProjectInput{
		IsArchived: ptr(true),
	})
	require.NoError(t, err)
	assert.True(t, updated.IsArchived)
}

func TestProject_Update_Forbidden(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "Project", "")
	_, err := svc.Update(ctx, "user-2", created.ID, service.UpdateProjectInput{Name: ptr("X")})
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestProject_Delete_Success(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "Project", "")
	err := svc.Delete(ctx, "user-1", created.ID)
	require.NoError(t, err)

	_, err = svc.GetByID(ctx, "user-1", created.ID)
	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProject_Delete_NotFound(t *testing.T) {
	svc := newProjectService()
	err := svc.Delete(context.Background(), "user-1", "nonexistent")
	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProject_Delete_Forbidden(t *testing.T) {
	svc := newProjectService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, "user-1", "Project", "")
	err := svc.Delete(ctx, "user-2", created.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}
