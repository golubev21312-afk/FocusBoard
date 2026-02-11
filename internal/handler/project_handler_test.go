package handler_test

import (
	"bytes"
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

// ─── mock ProjectRepository ───────────────────────────────────────────────

type mockProjRepo struct {
	projects map[string]*models.Project
	nextID   int
}

func newMockProjRepo() *mockProjRepo {
	return &mockProjRepo{projects: make(map[string]*models.Project)}
}

func (m *mockProjRepo) Create(_ context.Context, userID, name, color string) (*models.Project, error) {
	m.nextID++
	p := &models.Project{
		ID: fmt.Sprintf("proj-%d", m.nextID), UserID: userID,
		Name: name, Color: color, CreatedAt: time.Now(),
	}
	m.projects[p.ID] = p
	return p, nil
}

func (m *mockProjRepo) GetAllByUserID(_ context.Context, userID string, limit, offset int) ([]*models.Project, error) {
	var result []*models.Project
	for _, p := range m.projects {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	if offset >= len(result) {
		return []*models.Project{}, nil
	}
	result = result[offset:]
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *mockProjRepo) GetByID(_ context.Context, id string) (*models.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return p, nil
}

func (m *mockProjRepo) Update(_ context.Context, project *models.Project) (*models.Project, error) {
	if _, ok := m.projects[project.ID]; !ok {
		return nil, repository.ErrNotFound
	}
	m.projects[project.ID] = project
	return project, nil
}

func (m *mockProjRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.projects[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.projects, id)
	return nil
}

var _ repository.ProjectRepository = (*mockProjRepo)(nil)

// ─── test setup ───────────────────────────────────────────────────────────

const testUserID = "user-test-id"

func setupProjectRouter(userID string) (*gin.Engine, *service.ProjectService) {
	svc := service.NewProjectService(newMockProjRepo())
	h := handler.NewProjectHandler(svc)

	r := gin.New()
	// inject userID instead of real JWT middleware
	auth := func(c *gin.Context) {
		c.Set(middleware.UserIDKey, userID)
		c.Next()
	}

	api := r.Group("/api/projects", auth)
	api.GET("", h.GetAll)
	api.POST("", h.Create)
	api.PUT("/:id", h.Update)
	api.DELETE("/:id", h.Delete)

	return r, svc
}

func doJSON(r *gin.Engine, method, url string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, url, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestProjectCreate_Success(t *testing.T) {
	r, _ := setupProjectRouter(testUserID)

	w := doJSON(r, http.MethodPost, "/api/projects", map[string]string{
		"name": "My Project", "color": "#ff0000",
	})
	assert.Equal(t, http.StatusCreated, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "My Project", body["name"])
	assert.Equal(t, "#ff0000", body["color"])
	assert.NotEmpty(t, body["id"])
}

func TestProjectCreate_MissingName(t *testing.T) {
	r, _ := setupProjectRouter(testUserID)
	w := doJSON(r, http.MethodPost, "/api/projects", map[string]string{"color": "#fff"})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectGetAll_Empty(t *testing.T) {
	r, _ := setupProjectRouter(testUserID)
	w := doJSON(r, http.MethodGet, "/api/projects", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 0)
}

func TestProjectGetAll_ReturnsList(t *testing.T) {
	r, svc := setupProjectRouter(testUserID)
	ctx := context.Background()
	svc.Create(ctx, testUserID, "A", "")
	svc.Create(ctx, testUserID, "B", "")

	w := doJSON(r, http.MethodGet, "/api/projects", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 2)
}

func TestProjectGetAll_Pagination(t *testing.T) {
	r, svc := setupProjectRouter(testUserID)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		svc.Create(ctx, testUserID, fmt.Sprintf("P%d", i), "")
	}

	w := doJSON(r, http.MethodGet, "/api/projects?limit=2&offset=0", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var body []any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Len(t, body, 2)
}

func TestProjectUpdate_Name(t *testing.T) {
	r, svc := setupProjectRouter(testUserID)
	created, _ := svc.Create(context.Background(), testUserID, "Old", "")

	w := doJSON(r, http.MethodPut, "/api/projects/"+created.ID, map[string]string{"name": "New"})
	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "New", body["name"])
}

func TestProjectUpdate_Archive(t *testing.T) {
	r, svc := setupProjectRouter(testUserID)
	created, _ := svc.Create(context.Background(), testUserID, "Project", "")

	w := doJSON(r, http.MethodPut, "/api/projects/"+created.ID, map[string]any{"is_archived": true})
	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, true, body["is_archived"])
}

func TestProjectUpdate_NotFound(t *testing.T) {
	r, _ := setupProjectRouter(testUserID)
	w := doJSON(r, http.MethodPut, "/api/projects/nonexistent", map[string]string{"name": "X"})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectUpdate_Forbidden(t *testing.T) {
	// project owned by user-1, request comes from user-2
	r, svc := setupProjectRouter("user-2")
	created, _ := svc.Create(context.Background(), "user-1", "Project", "")

	w := doJSON(r, http.MethodPut, "/api/projects/"+created.ID, map[string]string{"name": "X"})
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestProjectDelete_Success(t *testing.T) {
	r, svc := setupProjectRouter(testUserID)
	created, _ := svc.Create(context.Background(), testUserID, "Project", "")

	w := doJSON(r, http.MethodDelete, "/api/projects/"+created.ID, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestProjectDelete_NotFound(t *testing.T) {
	r, _ := setupProjectRouter(testUserID)
	w := doJSON(r, http.MethodDelete, "/api/projects/nonexistent", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectDelete_Forbidden(t *testing.T) {
	r, svc := setupProjectRouter("user-2")
	created, _ := svc.Create(context.Background(), "user-1", "Project", "")

	w := doJSON(r, http.MethodDelete, "/api/projects/"+created.ID, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
}
