package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// NoticeHandler handles the notice board endpoints.
type NoticeHandler struct {
	service *services.NoticeService
}

// NewNoticeHandler creates a new NoticeHandler.
func NewNoticeHandler(service *services.NoticeService) *NoticeHandler {
	return &NoticeHandler{service: service}
}

func (h *NoticeHandler) List(c *gin.Context) {
	_, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	data, err := h.service.List(c.Request.Context(), role, utils.ParsePagination(c), c.Query("category"))
	if err != nil {
		handleDomainError(c, err, "failed to list notices")
		return
	}
	utils.Success(c, http.StatusOK, data, "Notices fetched successfully")
}

// PublicList handles GET /public/notices: only notices meant for everyone.
func (h *NoticeHandler) PublicList(c *gin.Context) {
	data, err := h.service.List(c.Request.Context(), "", utils.ParsePagination(c), c.Query("category"))
	if err != nil {
		handleDomainError(c, err, "failed to list notices")
		return
	}
	utils.Success(c, http.StatusOK, data, "Notices fetched successfully")
}

func (h *NoticeHandler) Create(c *gin.Context) {
	userID, _, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req models.NoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	n, err := h.service.Create(c.Request.Context(), userID, req)
	if err != nil {
		handleDomainError(c, err, "failed to create notice")
		return
	}
	utils.Success(c, http.StatusCreated, n, "Notice posted successfully")
}

func (h *NoticeHandler) Update(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req models.NoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	n, err := h.service.Update(c.Request.Context(), role, userID, id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update notice")
		return
	}
	utils.Success(c, http.StatusOK, n, "Notice updated successfully")
}

func (h *NoticeHandler) Delete(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), role, userID, id); err != nil {
		handleDomainError(c, err, "failed to delete notice")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Notice deleted successfully")
}
