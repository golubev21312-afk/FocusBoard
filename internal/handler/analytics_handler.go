package handler

import (
	"fmt"
	"io"
	"net/http"

	"focusboard/internal/middleware"

	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	analyticsURL string
}

func NewAnalyticsHandler(analyticsURL string) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsURL: analyticsURL}
}

func (h *AnalyticsHandler) proxy(c *gin.Context, path string) {
	userID := c.GetString(middleware.UserIDKey)
	url := fmt.Sprintf("%s%s?user_id=%s", h.analyticsURL, path, userID)

	resp, err := http.Get(url) //nolint:noctx
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "analytics service unavailable"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read analytics response"})
		return
	}

	c.Data(resp.StatusCode, "application/json; charset=utf-8", body)
}

// Overview godoc
// @Summary      Analytics overview
// @Description  Returns avg completion time, overdue ratio, workload coefficient and recommendations
// @Tags         analytics
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Security     BearerAuth
// @Router       /analytics/overview [get]
func (h *AnalyticsHandler) Overview(c *gin.Context) {
	h.proxy(c, "/analytics/overview")
}

// Productivity godoc
// @Summary      Analytics productivity
// @Description  Returns productivity by weekday and daily workload for the last 30 days
// @Tags         analytics
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Security     BearerAuth
// @Router       /analytics/productivity [get]
func (h *AnalyticsHandler) Productivity(c *gin.Context) {
	h.proxy(c, "/analytics/productivity")
}
