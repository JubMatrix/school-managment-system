package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// StudentHandler handles HTTP endpoints for students.
type StudentHandler struct {
	service *services.StudentService
}

// NewStudentHandler creates a new StudentHandler.
func NewStudentHandler(service *services.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

func (h *StudentHandler) Create(c *gin.Context) {
	var req models.CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	created, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create student")
		return
	}
	utils.Success(c, http.StatusCreated, created, "Student created successfully")
}

func (h *StudentHandler) List(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	classID, ok := parseOptionalPositiveQueryInt64(c, "class_id")
	if !ok {
		return
	}

	p := utils.ParsePagination(c)
	data, err := h.service.List(c.Request.Context(), role, userID, p, classID)
	if err != nil {
		handleDomainError(c, err, "failed to list students")
		return
	}
	utils.Success(c, http.StatusOK, data, "Students fetched successfully")
}

func (h *StudentHandler) GetMe(c *gin.Context) {
	userID, _, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	student, err := h.service.GetMe(c.Request.Context(), userID)
	if err != nil {
		handleDomainError(c, err, "failed to fetch student profile")
		return
	}
	utils.Success(c, http.StatusOK, student, "Student profile fetched successfully")
}

func (h *StudentHandler) GetByID(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	student, err := h.service.GetByID(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch student")
		return
	}
	utils.Success(c, http.StatusOK, student, "Student fetched successfully")
}

func (h *StudentHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.UpdateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update student")
		return
	}
	utils.Success(c, http.StatusOK, updated, "Student updated successfully")
}

func (h *StudentHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete student")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Student deleted successfully")
}
