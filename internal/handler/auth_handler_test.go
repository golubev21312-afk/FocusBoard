package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"focusboard/internal/handler"
	"focusboard/internal/models"
	"focusboard/internal/repository"
	"focusboard/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// ─── mocks (same as in service test, kept local) ──────────────────────────

type mockUserRepo struct {
	users  map[string]*models.User
	nextID int
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*models.User)}
}

func (m *mockUserRepo) Create(_ context.Context, email, passwordHash string) (*models.User, error) {
	m.nextID++
	u := &models.User{
		ID:           "user-id-1",
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	m.users[email] = u
	return u, nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*models.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrNotFound
}

type mockTokenRepo struct {
	tokens map[string]*models.RefreshToken
}

func newMockTokenRepo() *mockTokenRepo {
	return &mockTokenRepo{tokens: make(map[string]*models.RefreshToken)}
}

func (m *mockTokenRepo) Create(_ context.Context, userID, token string, expiresAt time.Time) (*models.RefreshToken, error) {
	rt := &models.RefreshToken{ID: "rt-1", UserID: userID, Token: token, ExpiresAt: expiresAt}
	m.tokens[token] = rt
	return rt, nil
}

func (m *mockTokenRepo) GetByToken(_ context.Context, token string) (*models.RefreshToken, error) {
	rt, ok := m.tokens[token]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return rt, nil
}

func (m *mockTokenRepo) DeleteByToken(_ context.Context, token string) error {
	delete(m.tokens, token)
	return nil
}

func (m *mockTokenRepo) DeleteByUserID(_ context.Context, userID string) error {
	for k, v := range m.tokens {
		if v.UserID == userID {
			delete(m.tokens, k)
		}
	}
	return nil
}

// ─── test setup ───────────────────────────────────────────────────────────

func setupRouter() (*gin.Engine, *service.AuthService) {
	svc := service.NewAuthService(
		newMockUserRepo(),
		newMockTokenRepo(),
		"test-secret-key-32bytes-long!!!!",
		15,
		30,
	)
	h := handler.NewAuthHandler(svc)

	r := gin.New()
	api := r.Group("/api/auth")
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)
	api.POST("/refresh", h.Refresh)
	api.POST("/logout", h.Logout)

	return r, svc
}

func postJSON(r *gin.Engine, url string, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestRegisterEndpoint_Success(t *testing.T) {
	r, _ := setupRouter()

	w := postJSON(r, "/api/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "secret123",
	})

	assert.Equal(t, http.StatusCreated, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.NotEmpty(t, body["access_token"])
	assert.NotEmpty(t, body["refresh_token"])
	assert.NotNil(t, body["user"])
}

func TestRegisterEndpoint_InvalidEmail(t *testing.T) {
	r, _ := setupRouter()

	w := postJSON(r, "/api/auth/register", map[string]string{
		"email":    "not-an-email",
		"password": "secret123",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegisterEndpoint_ShortPassword(t *testing.T) {
	r, _ := setupRouter()

	w := postJSON(r, "/api/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "123",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegisterEndpoint_Duplicate(t *testing.T) {
	r, _ := setupRouter()

	postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})
	w := postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestLoginEndpoint_Success(t *testing.T) {
	r, _ := setupRouter()

	postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})
	w := postJSON(r, "/api/auth/login", map[string]string{"email": "alice@example.com", "password": "secret123"})

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.NotEmpty(t, body["access_token"])
}

func TestLoginEndpoint_WrongPassword(t *testing.T) {
	r, _ := setupRouter()

	postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})
	w := postJSON(r, "/api/auth/login", map[string]string{"email": "alice@example.com", "password": "wrong"})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefreshEndpoint_Success(t *testing.T) {
	r, _ := setupRouter()

	regW := postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})
	var regBody map[string]any
	require.NoError(t, json.Unmarshal(regW.Body.Bytes(), &regBody))

	w := postJSON(r, "/api/auth/refresh", map[string]string{
		"refresh_token": regBody["refresh_token"].(string),
	})

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.NotEmpty(t, body["access_token"])
	assert.NotEmpty(t, body["refresh_token"])
}

func TestRefreshEndpoint_InvalidToken(t *testing.T) {
	r, _ := setupRouter()

	w := postJSON(r, "/api/auth/refresh", map[string]string{"refresh_token": "invalid-token"})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogoutEndpoint_Success(t *testing.T) {
	r, _ := setupRouter()

	regW := postJSON(r, "/api/auth/register", map[string]string{"email": "alice@example.com", "password": "secret123"})
	var regBody map[string]any
	require.NoError(t, json.Unmarshal(regW.Body.Bytes(), &regBody))
	refreshToken := regBody["refresh_token"].(string)

	w := postJSON(r, "/api/auth/logout", map[string]string{"refresh_token": refreshToken})
	assert.Equal(t, http.StatusOK, w.Code)

	// Token should be invalidated
	w2 := postJSON(r, "/api/auth/refresh", map[string]string{"refresh_token": refreshToken})
	assert.Equal(t, http.StatusUnauthorized, w2.Code)
}
