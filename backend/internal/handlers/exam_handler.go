package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// ExamHandler handles exams, marks and results.
type ExamHandler struct {
	service *services.ExamService
}

// NewExamHandler creates a new ExamHandler.
func NewExamHandler(service *services.ExamService) *ExamHandler {
	return &ExamHandler{service: service}
}

func (h *ExamHandler) List(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	classID, ok := parseOptionalPositiveQueryInt64(c, "class_id")
	if !ok {
		return
	}
	data, err := h.service.List(c.Request.Context(), role, userID, utils.ParsePagination(c), classID)
	if err != nil {
		handleDomainError(c, err, "failed to list exams")
		return
	}
	utils.Success(c, http.StatusOK, data, "Exams fetched successfully")
}

func (h *ExamHandler) Create(c *gin.Context) {
	var req models.ExamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	exam, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to create exam")
		return
	}
	utils.Success(c, http.StatusCreated, exam, "Exam created successfully")
}

func (h *ExamHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req models.ExamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	exam, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleDomainError(c, err, "failed to update exam")
		return
	}
	utils.Success(c, http.StatusOK, exam, "Exam updated successfully")
}

func (h *ExamHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete exam")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Exam deleted successfully")
}

func (h *ExamHandler) SaveMarks(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req models.SaveMarksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := h.service.SaveMarks(c.Request.Context(), role, userID, id, req); err != nil {
		handleDomainError(c, err, "failed to save marks")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Marks saved successfully")
}

func (h *ExamHandler) ClassSheet(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	sheet, err := h.service.ClassSheet(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to build result sheet")
		return
	}
	utils.Success(c, http.StatusOK, sheet, "Result sheet fetched successfully")
}

func (h *ExamHandler) StudentResults(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, ok := parseIDParam(c, "studentId")
	if !ok {
		return
	}
	res, err := h.service.StudentResults(c.Request.Context(), role, userID, id)
	if err != nil {
		handleDomainError(c, err, "failed to fetch results")
		return
	}
	utils.Success(c, http.StatusOK, res, "Results fetched successfully")
}

func (h *ExamHandler) MyResults(c *gin.Context) {
	userID, _, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	res, err := h.service.MyResults(c.Request.Context(), userID)
	if err != nil {
		handleDomainError(c, err, "failed to fetch results")
		return
	}
	utils.Success(c, http.StatusOK, res, "Results fetched successfully")
}

// PublicResults handles GET /api/v1/public/results/:roll (no login needed).
func (h *ExamHandler) PublicResults(c *gin.Context) {
	res, err := h.service.PublicResults(c.Request.Context(), c.Param("roll"))
	if err != nil {
		handleDomainError(c, err, "failed to fetch results")
		return
	}
	utils.Success(c, http.StatusOK, res, "Results fetched successfully")
}
