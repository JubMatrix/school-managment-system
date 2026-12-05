package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// FeeHandler handles fee endpoints.
type FeeHandler struct {
	service *services.FeeService
}

// NewFeeHandler creates a new FeeHandler.
func NewFeeHandler(service *services.FeeService) *FeeHandler {
	return &FeeHandler{service: service}
}

func (h *FeeHandler) List(c *gin.Context) {
	studentID, ok := parseOptionalPositiveQueryInt64(c, "student_id")
	if !ok {
		return
	}
	classID, ok := parseOptionalPositiveQueryInt64(c, "class_id")
	if !ok {
		return
	}
	filter := repository.FeeFilter{StudentID: studentID, ClassID: classID, Status: c.Query("status")}
	data, err := h.service.List(c.Request.Context(), utils.ParsePagination(c), filter)
	if err != nil {
		handleDomainError(c, err, "failed to list fees")
		return
	}
	utils.Success(c, http.StatusOK, data, "Fees fetched successfully")
}

// Mine handles GET /fees/me for students.
func (h *FeeHandler) Mine(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	data, err := h.service.ForStudent(c.Request.Context(), role, userID, 0)
	if err != nil {
		handleDomainError(c, err, "failed to fetch fees")
		return
	}
	utils.Success(c, http.StatusOK, data, "Fees fetched successfully")
}

// ForStudent handles GET /fees/student/:studentId for admins.
func (h *FeeHandler) ForStudent(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "studentId")
	if !ok {
		return
	}
	data, err := h.service.ForStudent(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch fees")
		return
	}
	utils.Success(c, http.StatusOK, data, "Fees fetched successfully")
}

func (h *FeeHandler) Create(c *gin.Context) {
	var req models.FeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	fee, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create fee")
		return
	}
	utils.Success(c, http.StatusCreated, fee, "Fee created successfully")
}

func (h *FeeHandler) CreateForClass(c *gin.Context) {
	var req models.ClassFeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	count, err := h.service.CreateForClass(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create fees")
		return
	}
	utils.Success(c, http.StatusCreated, gin.H{"created": count}, "Fees created successfully")
}

func (h *FeeHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req models.FeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	fee, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update fee")
		return
	}
	utils.Success(c, http.StatusOK, fee, "Fee updated successfully")
}

func (h *FeeHandler) SetStatus(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req models.FeeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	fee, err := h.service.SetStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		handleDomainError(c, err, "failed to update fee status")
		return
	}
	utils.Success(c, http.StatusOK, fee, "Fee status updated successfully")
}

func (h *FeeHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete fee")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Fee deleted successfully")
}
