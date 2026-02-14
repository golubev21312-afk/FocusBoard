package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// ─── mock TimeLogRepository ───────────────────────────────────────────────

type mockTimeLogRepo struct {
	logs   map[string]*models.TimeLog
	nextID int
}

func newMockTimeLogRepo() *mockTimeLogRepo {
	return &mockTimeLogRepo{logs: make(map[string]*models.TimeLog)}
}

func (m *mockTimeLogRepo) Create(_ context.Context, taskID string, startTime time.Time) (*models.TimeLog, error) {
	m.nextID++
	tl := &models.TimeLog{
		ID: fmt.Sprintf("tl-%d", m.nextID), TaskID: taskID, StartTime: startTime,
	}
	m.logs[tl.ID] = tl
	return tl, nil
}

func (m *mockTimeLogRepo) GetByTaskID(_ context.Context, taskID string) ([]*models.TimeLog, error) {
	var result []*models.TimeLog
	for _, tl := range m.logs {
		if tl.TaskID == taskID {
			result = append(result, tl)
		}
	}
	if result == nil {
		result = []*models.TimeLog{}
	}
	return result, nil
}

func (m *mockTimeLogRepo) GetActiveByTaskID(_ context.Context, taskID string) (*models.TimeLog, error) {
	for _, tl := range m.logs {
		if tl.TaskID == taskID && tl.EndTime == nil {
			return tl, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockTimeLogRepo) UpdateEndTime(_ context.Context, id string, endTime time.Time, dur int) (*models.TimeLog, error) {
	tl, ok := m.logs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	tl.EndTime = &endTime
	tl.DurationMinutes = &dur
	return tl, nil
}

var _ repository.TimeLogRepository = (*mockTimeLogRepo)(nil)

// ─── setup ────────────────────────────────────────────────────────────────

func setupTimeTrackingRouter(userID string) (*gin.Engine, *service.TaskService, *mockTaskProjRepo) {
	projRepo := newMockTaskProjRepo()
	taskRepo := newMockHandlerTaskRepo()
	taskSvc := service.NewTaskService(taskRepo, projRepo)
	timeLogRepo := newMockTimeLogRepo()
	ttSvc := service.NewTimeTrackingService(timeLogRepo, taskSvc)
	h := handler.NewTimeTrackingHandler(ttSvc)

	r := gin.New()
	auth := func(c *gin.Context) { c.Set(middleware.UserIDKey, userID); c.Next() }

	tasks := r.Group("/api/tasks", auth)
	tasks.POST("/:id/start", h.Start)
	tasks.POST("/:id/stop", h.Stop)
	tasks.GET("/:id/logs", h.GetLogs)

	return r, taskSvc, projRepo
}

func noBody(r *gin.Engine, method, url string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestTimeStart_Success(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	assert.Equal(t, http.StatusCreated, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, task.ID, body["task_id"])
	assert.Nil(t, body["end_time"])
}

func TestTimeStart_TaskNotFound(t *testing.T) {
	r, _, _ := setupTimeTrackingRouter("user-1")
	w := noBody(r, http.MethodPost, "/api/tasks/nonexistent/start")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTimeStart_Forbidden(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-2")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestTimeStart_AlreadyTracking(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestTimeStop_Success(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/stop")
	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.NotNil(t, body["end_time"])
	assert.NotNil(t, body["duration_minutes"])
}

func TestTimeStop_NoActiveTimer(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/stop")
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestTimeStop_Forbidden(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-2")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/stop")
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestTimeGetLogs_Empty(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodGet, "/api/tasks/"+task.ID+"/logs")
	assert.Equal(t, http.StatusOK, w.Code)
	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 0)
}

func TestTimeGetLogs_AfterCycles(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-1")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/stop")
	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/start")
	noBody(r, http.MethodPost, "/api/tasks/"+task.ID+"/stop")

	w := noBody(r, http.MethodGet, "/api/tasks/"+task.ID+"/logs")
	assert.Equal(t, http.StatusOK, w.Code)
	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 2)
}

func TestTimeGetLogs_Forbidden(t *testing.T) {
	r, taskSvc, projRepo := setupTimeTrackingRouter("user-2")
	ctx := context.Background()
	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	w := noBody(r, http.MethodGet, "/api/tasks/"+task.ID+"/logs")
	assert.Equal(t, http.StatusForbidden, w.Code)
}
