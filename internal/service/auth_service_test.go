package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"focusboard/internal/models"
	"focusboard/internal/repository"
	"focusboard/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── mock UserRepository ───────────────────────────────────────────────────

type mockUserRepo struct {
	users  map[string]*models.User
	nextID int
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*models.User)}
}

func (m *mockUserRepo) Create(_ context.Context, email, passwordHash string) (*models.User, error) {
	m.nextID++
	user := &models.User{
		ID:           fmt.Sprintf("user-%d", m.nextID),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	m.users[email] = user
	return user, nil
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

// ─── mock RefreshTokenRepository ──────────────────────────────────────────

type mockTokenRepo struct {
	tokens map[string]*models.RefreshToken
}

func newMockTokenRepo() *mockTokenRepo {
	return &mockTokenRepo{tokens: make(map[string]*models.RefreshToken)}
}

func (m *mockTokenRepo) Create(_ context.Context, userID, token string, expiresAt time.Time) (*models.RefreshToken, error) {
	rt := &models.RefreshToken{
		ID:        "rt-id",
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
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

// ─── helpers ──────────────────────────────────────────────────────────────

func newTestService() *service.AuthService {
	return service.NewAuthService(
		newMockUserRepo(),
		newMockTokenRepo(),
		"test-secret-key-32-bytes-long!!",
		15,
		30,
	)
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	svc := newTestService()

	resp, err := svc.Register(context.Background(), "user@example.com", "password123")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", resp.User.Email)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	_, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	_, err = svc.Register(ctx, "user@example.com", "anotherpass")
	assert.ErrorIs(t, err, service.ErrUserAlreadyExists)
}

func TestLogin_Success(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	_, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	resp, err := svc.Login(ctx, "user@example.com", "password123")
	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	_, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	_, err = svc.Login(ctx, "user@example.com", "wrongpassword")
	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc := newTestService()

	_, err := svc.Login(context.Background(), "nobody@example.com", "password")
	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestRefreshTokens_Success(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	resp, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	newPair, err := svc.RefreshTokens(ctx, resp.RefreshToken)
	require.NoError(t, err)
	assert.NotEmpty(t, newPair.AccessToken)
	assert.NotEmpty(t, newPair.RefreshToken)
	assert.NotEqual(t, resp.RefreshToken, newPair.RefreshToken, "old refresh token must be rotated")
}

func TestRefreshTokens_InvalidToken(t *testing.T) {
	svc := newTestService()

	_, err := svc.RefreshTokens(context.Background(), "nonexistent-token")
	assert.ErrorIs(t, err, service.ErrInvalidToken)
}

func TestRefreshTokens_OldTokenInvalidatedAfterRotation(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	resp, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	_, err = svc.RefreshTokens(ctx, resp.RefreshToken)
	require.NoError(t, err)

	// Old token must not work anymore
	_, err = svc.RefreshTokens(ctx, resp.RefreshToken)
	assert.ErrorIs(t, err, service.ErrInvalidToken)
}

func TestLogout_Success(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	resp, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	err = svc.Logout(ctx, resp.RefreshToken)
	require.NoError(t, err)

	// After logout, refresh token must be invalid
	_, err = svc.RefreshTokens(ctx, resp.RefreshToken)
	assert.ErrorIs(t, err, service.ErrInvalidToken)
}

func TestValidateAccessToken_Success(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	resp, err := svc.Register(ctx, "user@example.com", "password123")
	require.NoError(t, err)

	userID, err := svc.ValidateAccessToken(resp.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, resp.User.ID, userID)
}

func TestValidateAccessToken_Invalid(t *testing.T) {
	svc := newTestService()

	_, err := svc.ValidateAccessToken("not.a.token")
	assert.ErrorIs(t, err, service.ErrInvalidToken)

	// Token signed with wrong secret
	other := service.NewAuthService(
		newMockUserRepo(),
		newMockTokenRepo(),
		"different-secret-key!!!!!!!!!!!!",
		15,
		30,
	)
	resp, err := other.Register(context.Background(), "x@x.com", "password123")
	require.NoError(t, err)

	_, err = svc.ValidateAccessToken(resp.AccessToken)
	assert.ErrorIs(t, err, service.ErrInvalidToken)
}

// compile-time interface checks
var _ repository.UserRepository = (*mockUserRepo)(nil)
var _ repository.RefreshTokenRepository = (*mockTokenRepo)(nil)

// keep imports used
var _ = fmt.Sprintf
var _ = errors.New
