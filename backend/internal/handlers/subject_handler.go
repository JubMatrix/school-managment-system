package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// SubjectHandler handles HTTP endpoints for subjects.
type SubjectHandler struct {
	service *services.SubjectService
}

// NewSubjectHandler creates a new SubjectHandler.
func NewSubjectHandler(service *services.SubjectService) *SubjectHandler {
	return &SubjectHandler{service: service}
}

func (h *SubjectHandler) Create(c *gin.Context) {
	var req models.SubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	created, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create subject")
		return
	}
	utils.Success(c, http.StatusCreated, created, "Subject created successfully")
}

func (h *SubjectHandler) List(c *gin.Context) {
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
		handleDomainError(c, err, "failed to list subjects")
		return
	}
	utils.Success(c, http.StatusOK, data, "Subjects fetched successfully")
}

func (h *SubjectHandler) GetByID(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	subject, err := h.service.GetByID(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch subject")
		return
	}
	utils.Success(c, http.StatusOK, subject, "Subject fetched successfully")
}

func (h *SubjectHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.SubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update subject")
		return
	}
	utils.Success(c, http.StatusOK, updated, "Subject updated successfully")
}

func (h *SubjectHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete subject")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Subject deleted successfully")
}
