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

// ─── mock TaskRepository ───────────────────────────────────────────────────

type mockTaskRepo struct {
	tasks  map[string]*models.Task
	nextID int
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[string]*models.Task)}
}

func (m *mockTaskRepo) Create(_ context.Context, projectID, title, description, status, priority string, estimatedMinutes *int, dueDate *time.Time) (*models.Task, error) {
	m.nextID++
	t := &models.Task{
		ID:               fmt.Sprintf("task-%d", m.nextID),
		ProjectID:        projectID,
		Title:            title,
		Description:      description,
		Status:           status,
		Priority:         priority,
		EstimatedMinutes: estimatedMinutes,
		DueDate:          dueDate,
		CreatedAt:        time.Now(),
	}
	m.tasks[t.ID] = t
	return t, nil
}

func (m *mockTaskRepo) GetByID(_ context.Context, id string) (*models.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return t, nil
}

func (m *mockTaskRepo) Update(_ context.Context, task *models.Task) (*models.Task, error) {
	if _, ok := m.tasks[task.ID]; !ok {
		return nil, repository.ErrNotFound
	}
	m.tasks[task.ID] = task
	return task, nil
}

func (m *mockTaskRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}

func (m *mockTaskRepo) GetAll(_ context.Context, filter repository.TaskFilter) ([]*models.Task, error) {
	var result []*models.Task
	for _, t := range m.tasks {
		if filter.ProjectID != "" && t.ProjectID != filter.ProjectID {
			continue
		}
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Priority != "" && t.Priority != filter.Priority {
			continue
		}
		result = append(result, t)
	}
	if result == nil {
		result = []*models.Task{}
	}
	return result, nil
}

var _ repository.TaskRepository = (*mockTaskRepo)(nil)

// ─── helper ───────────────────────────────────────────────────────────────

func newTaskService() (*service.TaskService, *mockProjectRepo) {
	projRepo := newMockProjectRepo()
	taskRepo := newMockTaskRepo()
	svc := service.NewTaskService(taskRepo, projRepo)
	return svc, projRepo
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// ─── tests ────────────────────────────────────────────────────────────────

func TestTask_Create_Success(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "My Project", "")

	task, err := svc.Create(ctx, "user-1", proj.ID, "Fix bug", "", "", "", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "Fix bug", task.Title)
	assert.Equal(t, "backlog", task.Status)   // default
	assert.Equal(t, "medium", task.Priority) // default
	assert.Equal(t, proj.ID, task.ProjectID)
}

func TestTask_Create_ProjectNotFound(t *testing.T) {
	svc, _ := newTaskService()
	_, err := svc.Create(context.Background(), "user-1", "nonexistent-proj", "Task", "", "", "", nil, nil)
	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestTask_Create_Forbidden(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "Project", "")

	_, err := svc.Create(ctx, "user-2", proj.ID, "Task", "", "", "", nil, nil)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestTask_GetAll_FilterByProject(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()

	p1, _ := projRepo.Create(ctx, "user-1", "P1", "")
	p2, _ := projRepo.Create(ctx, "user-1", "P2", "")

	svc.Create(ctx, "user-1", p1.ID, "Task A", "", "", "", nil, nil)
	svc.Create(ctx, "user-1", p1.ID, "Task B", "", "", "", nil, nil)
	svc.Create(ctx, "user-1", p2.ID, "Task C", "", "", "", nil, nil)

	tasks, err := svc.GetAll(ctx, "user-1", repository.TaskFilter{ProjectID: p1.ID})
	require.NoError(t, err)
	assert.Len(t, tasks, 2)
}

func TestTask_GetAll_FilterByStatus(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")

	svc.Create(ctx, "user-1", proj.ID, "T1", "", "todo", "", nil, nil)
	svc.Create(ctx, "user-1", proj.ID, "T2", "", "done", "", nil, nil)
	svc.Create(ctx, "user-1", proj.ID, "T3", "", "todo", "", nil, nil)

	tasks, err := svc.GetAll(ctx, "user-1", repository.TaskFilter{Status: "todo"})
	require.NoError(t, err)
	assert.Len(t, tasks, 2)
}

func TestTask_GetAll_FilterByPriority(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")

	svc.Create(ctx, "user-1", proj.ID, "T1", "", "", "high", nil, nil)
	svc.Create(ctx, "user-1", proj.ID, "T2", "", "", "low", nil, nil)

	tasks, err := svc.GetAll(ctx, "user-1", repository.TaskFilter{Priority: "high"})
	require.NoError(t, err)
	assert.Len(t, tasks, 1)
	assert.Equal(t, "high", tasks[0].Priority)
}

func TestTask_Update_Title(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Old Title", "", "", "", nil, nil)

	updated, err := svc.Update(ctx, "user-1", task.ID, service.UpdateTaskInput{Title: strPtr("New Title")})
	require.NoError(t, err)
	assert.Equal(t, "New Title", updated.Title)
}

func TestTask_Update_StatusDone_SetsCompletedAt(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "todo", "", nil, nil)

	updated, err := svc.Update(ctx, "user-1", task.ID, service.UpdateTaskInput{Status: strPtr("done")})
	require.NoError(t, err)
	assert.Equal(t, "done", updated.Status)
	assert.NotNil(t, updated.CompletedAt)
}

func TestTask_Update_StatusFromDone_ClearsCompletedAt(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "todo", "", nil, nil)

	// Move to done
	task2, _ := svc.Update(ctx, "user-1", task.ID, service.UpdateTaskInput{Status: strPtr("done")})
	require.NotNil(t, task2.CompletedAt)

	// Move back to in_progress
	task3, err := svc.Update(ctx, "user-1", task.ID, service.UpdateTaskInput{Status: strPtr("in_progress")})
	require.NoError(t, err)
	assert.Nil(t, task3.CompletedAt)
}

func TestTask_Update_EstimatedMinutes(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	updated, err := svc.Update(ctx, "user-1", task.ID, service.UpdateTaskInput{EstimatedMinutes: intPtr(90)})
	require.NoError(t, err)
	require.NotNil(t, updated.EstimatedMinutes)
	assert.Equal(t, 90, *updated.EstimatedMinutes)
}

func TestTask_Update_NotFound(t *testing.T) {
	svc, _ := newTaskService()
	_, err := svc.Update(context.Background(), "user-1", "bad-id", service.UpdateTaskInput{Title: strPtr("X")})
	assert.ErrorIs(t, err, service.ErrTaskNotFound)
}

func TestTask_Update_Forbidden(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.Update(ctx, "user-2", task.ID, service.UpdateTaskInput{Title: strPtr("X")})
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestTask_Delete_Success(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	err := svc.Delete(ctx, "user-1", task.ID)
	require.NoError(t, err)

	_, err = svc.GetByID(ctx, "user-1", task.ID)
	assert.ErrorIs(t, err, service.ErrTaskNotFound)
}

func TestTask_Delete_Forbidden(t *testing.T) {
	svc, projRepo := newTaskService()
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	err := svc.Delete(ctx, "user-2", task.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}
