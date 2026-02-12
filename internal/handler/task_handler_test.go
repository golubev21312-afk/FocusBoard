package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"focusboard/internal/handler"
	"focusboard/internal/middleware"
	"focusboard/internal/models"
	"focusboard/internal/repository"
	"focusboard/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── mocks ────────────────────────────────────────────────────────────────

type mockTaskProjRepo struct {
	projects map[string]*models.Project
	nextID   int
}

func newMockTaskProjRepo() *mockTaskProjRepo {
	return &mockTaskProjRepo{projects: make(map[string]*models.Project)}
}

func (m *mockTaskProjRepo) Create(_ context.Context, userID, name, color string) (*models.Project, error) {
	m.nextID++
	p := &models.Project{ID: fmt.Sprintf("proj-%d", m.nextID), UserID: userID, Name: name, Color: color}
	m.projects[p.ID] = p
	return p, nil
}
func (m *mockTaskProjRepo) GetAllByUserID(_ context.Context, _ string, _, _ int) ([]*models.Project, error) {
	return nil, nil
}
func (m *mockTaskProjRepo) GetByID(_ context.Context, id string) (*models.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return p, nil
}
func (m *mockTaskProjRepo) Update(_ context.Context, p *models.Project) (*models.Project, error) {
	m.projects[p.ID] = p
	return p, nil
}
func (m *mockTaskProjRepo) Delete(_ context.Context, id string) error {
	delete(m.projects, id)
	return nil
}

type mockHandlerTaskRepo struct {
	tasks  map[string]*models.Task
	nextID int
}

func newMockHandlerTaskRepo() *mockHandlerTaskRepo {
	return &mockHandlerTaskRepo{tasks: make(map[string]*models.Task)}
}

func (m *mockHandlerTaskRepo) Create(_ context.Context, projectID, title, description, status, priority string, est *int, due *time.Time) (*models.Task, error) {
	m.nextID++
	t := &models.Task{
		ID: fmt.Sprintf("task-%d", m.nextID), ProjectID: projectID,
		Title: title, Description: description, Status: status, Priority: priority,
		EstimatedMinutes: est, DueDate: due, CreatedAt: time.Now(),
	}
	m.tasks[t.ID] = t
	return t, nil
}
func (m *mockHandlerTaskRepo) GetByID(_ context.Context, id string) (*models.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return t, nil
}
func (m *mockHandlerTaskRepo) Update(_ context.Context, task *models.Task) (*models.Task, error) {
	if _, ok := m.tasks[task.ID]; !ok {
		return nil, repository.ErrNotFound
	}
	m.tasks[task.ID] = task
	return task, nil
}
func (m *mockHandlerTaskRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}
func (m *mockHandlerTaskRepo) GetAll(_ context.Context, filter repository.TaskFilter) ([]*models.Task, error) {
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

var _ repository.TaskRepository = (*mockHandlerTaskRepo)(nil)
var _ repository.ProjectRepository = (*mockTaskProjRepo)(nil)

// ─── setup ────────────────────────────────────────────────────────────────

func setupTaskRouter(userID string) (*gin.Engine, *service.TaskService, *mockTaskProjRepo) {
	projRepo := newMockTaskProjRepo()
	taskRepo := newMockHandlerTaskRepo()
	svc := service.NewTaskService(taskRepo, projRepo)
	h := handler.NewTaskHandler(svc)

	r := gin.New()
	auth := func(c *gin.Context) { c.Set(middleware.UserIDKey, userID); c.Next() }

	api := r.Group("/api/tasks", auth)
	api.GET("", h.GetAll)
	api.POST("", h.Create)
	api.PUT("/:id", h.Update)
	api.DELETE("/:id", h.Delete)

	return r, svc, projRepo
}

func jsonReq(r *gin.Engine, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestTaskCreate_Success(t *testing.T) {
	r, _, projRepo := setupTaskRouter("user-1")
	proj, _ := projRepo.Create(context.Background(), "user-1", "P", "")

	w := jsonReq(r, http.MethodPost, "/api/tasks",
		fmt.Sprintf(`{"project_id":%q,"title":"Fix bug","priority":"high"}`, proj.ID))

	assert.Equal(t, http.StatusCreated, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "Fix bug", body["title"])
	assert.Equal(t, "high", body["priority"])
	assert.Equal(t, "backlog", body["status"]) // default
}

func TestTaskCreate_MissingTitle(t *testing.T) {
	r, _, projRepo := setupTaskRouter("user-1")
	proj, _ := projRepo.Create(context.Background(), "user-1", "P", "")

	w := jsonReq(r, http.MethodPost, "/api/tasks",
		fmt.Sprintf(`{"project_id":%q}`, proj.ID))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskCreate_InvalidStatus(t *testing.T) {
	r, _, projRepo := setupTaskRouter("user-1")
	proj, _ := projRepo.Create(context.Background(), "user-1", "P", "")

	w := jsonReq(r, http.MethodPost, "/api/tasks",
		fmt.Sprintf(`{"project_id":%q,"title":"T","status":"invalid"}`, proj.ID))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskCreate_ForbiddenProject(t *testing.T) {
	r, _, projRepo := setupTaskRouter("user-2")
	proj, _ := projRepo.Create(context.Background(), "user-1", "P", "")

	w := jsonReq(r, http.MethodPost, "/api/tasks",
		fmt.Sprintf(`{"project_id":%q,"title":"T"}`, proj.ID))
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestTaskGetAll_Empty(t *testing.T) {
	r, _, _ := setupTaskRouter("user-1")
	w := jsonReq(r, http.MethodGet, "/api/tasks", "")
	assert.Equal(t, http.StatusOK, w.Code)
	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 0)
}

func TestTaskGetAll_FilterByProject(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-1")
	ctx := context.Background()
	p1, _ := projRepo.Create(ctx, "user-1", "P1", "")
	p2, _ := projRepo.Create(ctx, "user-1", "P2", "")
	svc.Create(ctx, "user-1", p1.ID, "T1", "", "", "", nil, nil)
	svc.Create(ctx, "user-1", p2.ID, "T2", "", "", "", nil, nil)

	w := jsonReq(r, http.MethodGet, "/api/tasks?project_id="+p1.ID, "")
	assert.Equal(t, http.StatusOK, w.Code)
	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 1)
}

func TestTaskGetAll_FilterByStatus(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	svc.Create(ctx, "user-1", proj.ID, "T1", "", "done", "", nil, nil)
	svc.Create(ctx, "user-1", proj.ID, "T2", "", "todo", "", nil, nil)

	w := jsonReq(r, http.MethodGet, "/api/tasks?status=done", "")
	assert.Equal(t, http.StatusOK, w.Code)
	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 1)
}

func TestTaskUpdate_StatusToDone(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "todo", "", nil, nil)

	w := jsonReq(r, http.MethodPut, "/api/tasks/"+task.ID, `{"status":"done"}`)
	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "done", body["status"])
	assert.NotNil(t, body["completed_at"])
}

func TestTaskUpdate_InvalidStatus(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := jsonReq(r, http.MethodPut, "/api/tasks/"+task.ID, `{"status":"flying"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskUpdate_NotFound(t *testing.T) {
	r, _, _ := setupTaskRouter("user-1")
	w := jsonReq(r, http.MethodPut, "/api/tasks/nonexistent", `{"title":"X"}`)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTaskDelete_Success(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := jsonReq(r, http.MethodDelete, "/api/tasks/"+task.ID, "")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTaskDelete_NotFound(t *testing.T) {
	r, _, _ := setupTaskRouter("user-1")
	w := jsonReq(r, http.MethodDelete, "/api/tasks/nonexistent", "")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTaskDelete_Forbidden(t *testing.T) {
	r, svc, projRepo := setupTaskRouter("user-2")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := svc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := jsonReq(r, http.MethodDelete, "/api/tasks/"+task.ID, "")
	assert.Equal(t, http.StatusForbidden, w.Code)
}
