package handler

import (
	"errors"
	"net/http"

	"focusboard/internal/middleware"
	"focusboard/internal/service"

	"github.com/gin-gonic/gin"
)

type TimeTrackingHandler struct {
	svc *service.TimeTrackingService
}

func NewTimeTrackingHandler(svc *service.TimeTrackingService) *TimeTrackingHandler {
	return &TimeTrackingHandler{svc: svc}
}

func timeTrackingError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	case errors.Is(err, service.ErrAlreadyTracking):
		c.JSON(http.StatusConflict, gin.H{"error": "timer already running for this task"})
	case errors.Is(err, service.ErrNoActiveTracking):
		c.JSON(http.StatusConflict, gin.H{"error": "no active timer for this task"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// Start godoc
// @Summary      Start timer
// @Description  Starts a time log for the given task. Returns 409 if a timer is already running.
// @Tags         time-tracking
// @Produce      json
// @Param        id   path      string  true  "Task ID"
// @Success      201  {object}  models.TimeLog
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      409  {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks/{id}/start [post]
func (h *TimeTrackingHandler) Start(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	taskID := c.Param("id")

	log, err := h.svc.Start(c.Request.Context(), userID, taskID)
	if err != nil {
		timeTrackingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, log)
}

// Stop godoc
// @Summary      Stop timer
// @Description  Stops the active time log for the given task and calculates duration_minutes.
// @Tags         time-tracking
// @Produce      json
// @Param        id   path      string  true  "Task ID"
// @Success      200  {object}  models.TimeLog
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      409  {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks/{id}/stop [post]
func (h *TimeTrackingHandler) Stop(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	taskID := c.Param("id")

	log, err := h.svc.Stop(c.Request.Context(), userID, taskID)
	if err != nil {
		timeTrackingError(c, err)
		return
	}
	c.JSON(http.StatusOK, log)
}

// GetLogs godoc
// @Summary      Get time logs
// @Description  Returns all time logs for a task ordered by start_time DESC
// @Tags         time-tracking
// @Produce      json
// @Param        id   path      string  true  "Task ID"
// @Success      200  {array}   models.TimeLog
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks/{id}/logs [get]
func (h *TimeTrackingHandler) GetLogs(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	taskID := c.Param("id")

	logs, err := h.svc.GetLogs(c.Request.Context(), userID, taskID)
	if err != nil {
		timeTrackingError(c, err)
		return
	}
	c.JSON(http.StatusOK, logs)
}
