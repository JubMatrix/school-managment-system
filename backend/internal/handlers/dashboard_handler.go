package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// DashboardHandler serves the role based overview pages.
type DashboardHandler struct {
	service *services.DashboardService
}

// NewDashboardHandler creates a new DashboardHandler.
func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

// Get handles GET /api/v1/dashboard and answers with the shape that fits the caller's role.
func (h *DashboardHandler) Get(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var (
		data any
		err  error
	)
	if role == models.RoleStudent {
		data, err = h.service.Student(c.Request.Context(), userID)
	} else {
		data, err = h.service.Staff(c.Request.Context(), role, userID)
	}
	if err != nil {
		handleDomainError(c, err, "failed to load dashboard")
		return
	}
	utils.Success(c, http.StatusOK, data, "Dashboard fetched successfully")
}
