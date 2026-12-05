package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// TeacherHandler handles HTTP endpoints for teachers.
type TeacherHandler struct {
	service *services.TeacherService
}

// NewTeacherHandler creates a new TeacherHandler.
func NewTeacherHandler(service *services.TeacherService) *TeacherHandler {
	return &TeacherHandler{service: service}
}

func (h *TeacherHandler) Create(c *gin.Context) {
	var req models.CreateTeacherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	created, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create teacher")
		return
	}
	utils.Success(c, http.StatusCreated, created, "Teacher created successfully")
}

func (h *TeacherHandler) List(c *gin.Context) {
	p := utils.ParsePagination(c)
	data, err := h.service.List(c.Request.Context(), p)
	if err != nil {
		handleDomainError(c, err, "failed to list teachers")
		return
	}
	utils.Success(c, http.StatusOK, data, "Teachers fetched successfully")
}

func (h *TeacherHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	teacher, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch teacher")
		return
	}
	utils.Success(c, http.StatusOK, teacher, "Teacher fetched successfully")
}

func (h *TeacherHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.UpdateTeacherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update teacher")
		return
	}
	utils.Success(c, http.StatusOK, updated, "Teacher updated successfully")
}

func (h *TeacherHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete teacher")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Teacher deleted successfully")
}
