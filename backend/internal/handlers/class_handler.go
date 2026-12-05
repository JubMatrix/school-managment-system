package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// ClassHandler handles HTTP endpoints for classes.
type ClassHandler struct {
	service *services.ClassService
}

// NewClassHandler creates a new ClassHandler.
func NewClassHandler(service *services.ClassService) *ClassHandler {
	return &ClassHandler{service: service}
}

func (h *ClassHandler) Create(c *gin.Context) {
	var req models.ClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	created, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create class")
		return
	}
	utils.Success(c, http.StatusCreated, created, "Class created successfully")
}

func (h *ClassHandler) List(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	p := utils.ParsePagination(c)
	data, err := h.service.List(c.Request.Context(), role, userID, p)
	if err != nil {
		handleDomainError(c, err, "failed to list classes")
		return
	}
	utils.Success(c, http.StatusOK, data, "Classes fetched successfully")
}

func (h *ClassHandler) GetByID(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	class, err := h.service.GetByID(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch class")
		return
	}
	utils.Success(c, http.StatusOK, class, "Class fetched successfully")
}

func (h *ClassHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.ClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update class")
		return
	}
	utils.Success(c, http.StatusOK, updated, "Class updated successfully")
}

func (h *ClassHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete class")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Class deleted successfully")
}
