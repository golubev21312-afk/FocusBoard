package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"focusboard/internal/middleware"
	"focusboard/internal/repository"
	"focusboard/internal/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

type createTaskRequest struct {
	ProjectID        string     `json:"project_id"        binding:"required"`
	Title            string     `json:"title"             binding:"required"`
	Description      string     `json:"description"`
	Status           string     `json:"status"            binding:"omitempty,oneof=backlog todo in_progress done cancelled"`
	Priority         string     `json:"priority"          binding:"omitempty,oneof=low medium high critical"`
	EstimatedMinutes *int       `json:"estimated_minutes"`
	DueDate          *time.Time `json:"due_date"`
}

type updateTaskRequest struct {
	Title            *string    `json:"title"`
	Description      *string    `json:"description"`
	Status           *string    `json:"status"    binding:"omitempty,oneof=backlog todo in_progress done cancelled"`
	Priority         *string    `json:"priority"  binding:"omitempty,oneof=low medium high critical"`
	EstimatedMinutes *int       `json:"estimated_minutes"`
	DueDate          *time.Time `json:"due_date"`
}

func taskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
	case errors.Is(err, service.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// GetAll godoc
// @Summary      List tasks
// @Description  Returns tasks with optional filters. All results are scoped to the authenticated user.
// @Tags         tasks
// @Produce      json
// @Param        project_id  query     string  false  "Filter by project ID"
// @Param        status      query     string  false  "Filter by status (backlog|todo|in_progress|done|cancelled)"
// @Param        priority    query     string  false  "Filter by priority (low|medium|high|critical)"
// @Param        limit       query     int     false  "Items per page (default 50)"
// @Param        offset      query     int     false  "Offset (default 0)"
// @Success      200         {array}   models.Task
// @Failure      401         {object}  map[string]string
// @Failure      403         {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks [get]
func (h *TaskHandler) GetAll(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	filter := repository.TaskFilter{
		ProjectID: c.Query("project_id"),
		Status:    c.Query("status"),
		Priority:  c.Query("priority"),
		Limit:     limit,
		Offset:    offset,
	}

	tasks, err := h.taskService.GetAll(c.Request.Context(), userID, filter)
	if err != nil {
		taskError(c, err)
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// Create godoc
// @Summary      Create task
// @Description  Creates a new task inside a project owned by the authenticated user
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        body  body      createTaskRequest  true  "Task data"
// @Success      201   {object}  models.Task
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)

	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskService.Create(
		c.Request.Context(),
		userID, req.ProjectID, req.Title, req.Description,
		req.Status, req.Priority,
		req.EstimatedMinutes, req.DueDate,
	)
	if err != nil {
		taskError(c, err)
		return
	}
	c.JSON(http.StatusCreated, task)
}

// Update godoc
// @Summary      Update task
// @Description  Updates any field of a task. Status change to 'done' auto-sets completed_at.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "Task ID"
// @Param        body  body      updateTaskRequest  true  "Fields to update"
// @Success      200   {object}  models.Task
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	taskID := c.Param("id")

	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := service.UpdateTaskInput{
		Title:            req.Title,
		Description:      req.Description,
		Status:           req.Status,
		Priority:         req.Priority,
		EstimatedMinutes: req.EstimatedMinutes,
		DueDate:          req.DueDate,
	}

	task, err := h.taskService.Update(c.Request.Context(), userID, taskID, input)
	if err != nil {
		taskError(c, err)
		return
	}
	c.JSON(http.StatusOK, task)
}

// Delete godoc
// @Summary      Delete task
// @Description  Permanently deletes a task
// @Tags         tasks
// @Produce      json
// @Param        id   path      string  true  "Task ID"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Security     BearerAuth
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	taskID := c.Param("id")

	if err := h.taskService.Delete(c.Request.Context(), userID, taskID); err != nil {
		taskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}
