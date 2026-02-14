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
		ID:        fmt.Sprintf("log-%d", m.nextID),
		TaskID:    taskID,
		StartTime: startTime,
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

func (m *mockTimeLogRepo) UpdateEndTime(_ context.Context, id string, endTime time.Time, durationMinutes int) (*models.TimeLog, error) {
	tl, ok := m.logs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	tl.EndTime = &endTime
	tl.DurationMinutes = &durationMinutes
	return tl, nil
}

var _ repository.TimeLogRepository = (*mockTimeLogRepo)(nil)

// ─── setup ────────────────────────────────────────────────────────────────

func newTimeTrackingSetup() (*service.TimeTrackingService, *service.TaskService, *mockProjectRepo) {
	projRepo := newMockProjectRepo()
	taskRepo := newMockTaskRepo()
	taskSvc := service.NewTaskService(taskRepo, projRepo)
	timeLogRepo := newMockTimeLogRepo()
	svc := service.NewTimeTrackingService(timeLogRepo, taskSvc)
	return svc, taskSvc, projRepo
}

// ─── tests ────────────────────────────────────────────────────────────────

func TestTimeTracking_Start_Success(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	log, err := svc.Start(ctx, "user-1", task.ID)
	require.NoError(t, err)
	assert.Equal(t, task.ID, log.TaskID)
	assert.Nil(t, log.EndTime)
	assert.Nil(t, log.DurationMinutes)
}

func TestTimeTracking_Start_AlreadyTracking(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.Start(ctx, "user-1", task.ID)
	require.NoError(t, err)

	_, err = svc.Start(ctx, "user-1", task.ID)
	assert.ErrorIs(t, err, service.ErrAlreadyTracking)
}

func TestTimeTracking_Start_TaskNotFound(t *testing.T) {
	svc, _, _ := newTimeTrackingSetup()
	_, err := svc.Start(context.Background(), "user-1", "nonexistent")
	assert.ErrorIs(t, err, service.ErrTaskNotFound)
}

func TestTimeTracking_Start_Forbidden(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.Start(ctx, "user-2", task.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestTimeTracking_Stop_Success(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.Start(ctx, "user-1", task.ID)
	require.NoError(t, err)

	log, err := svc.Stop(ctx, "user-1", task.ID)
	require.NoError(t, err)
	assert.NotNil(t, log.EndTime)
	assert.NotNil(t, log.DurationMinutes)
	assert.GreaterOrEqual(t, *log.DurationMinutes, 1) // minimum 1 minute
}

func TestTimeTracking_Stop_NoActiveTimer(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.Stop(ctx, "user-1", task.ID)
	assert.ErrorIs(t, err, service.ErrNoActiveTracking)
}

func TestTimeTracking_Stop_Forbidden(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)
	svc.Start(ctx, "user-1", task.ID)

	_, err := svc.Stop(ctx, "user-2", task.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestTimeTracking_StartStopCycle(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	// First cycle
	_, err := svc.Start(ctx, "user-1", task.ID)
	require.NoError(t, err)
	_, err = svc.Stop(ctx, "user-1", task.ID)
	require.NoError(t, err)

	// Second cycle — should work after first stop
	_, err = svc.Start(ctx, "user-1", task.ID)
	require.NoError(t, err)
}

func TestTimeTracking_GetLogs_Empty(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	logs, err := svc.GetLogs(ctx, "user-1", task.ID)
	require.NoError(t, err)
	assert.NotNil(t, logs)
	assert.Len(t, logs, 0)
}

func TestTimeTracking_GetLogs_AfterStartStop(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	svc.Start(ctx, "user-1", task.ID)
	svc.Stop(ctx, "user-1", task.ID)
	svc.Start(ctx, "user-1", task.ID)
	svc.Stop(ctx, "user-1", task.ID)

	logs, err := svc.GetLogs(ctx, "user-1", task.ID)
	require.NoError(t, err)
	assert.Len(t, logs, 2)
}

func TestTimeTracking_GetLogs_Forbidden(t *testing.T) {
	svc, taskSvc, projRepo := newTimeTrackingSetup()
	ctx := context.Background()

	proj, _ := projRepo.Create(ctx, "user-1", "P", "")
	task, _ := taskSvc.Create(ctx, "user-1", proj.ID, "Task", "", "", "", nil, nil)

	_, err := svc.GetLogs(ctx, "user-2", task.ID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}
