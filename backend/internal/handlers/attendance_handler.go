package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// AttendanceHandler handles HTTP endpoints for attendance marking and reports.
type AttendanceHandler struct {
	service *services.AttendanceService
}

// NewAttendanceHandler creates a new AttendanceHandler.
func NewAttendanceHandler(service *services.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{service: service}
}

func (h *AttendanceHandler) MarkBulk(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.MarkAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	records, err := h.service.MarkBulk(c.Request.Context(), role, userID, req)
	if err != nil {
		if errors.Is(err, repository.ErrStudentNotInClass) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		handleDomainError(c, err, "failed to mark attendance")
		return
	}

	utils.Success(c, http.StatusOK, records, "Attendance marked successfully")
}

func (h *AttendanceHandler) List(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	classID, ok := parseOptionalPositiveQueryInt64(c, "class_id")
	if !ok {
		return
	}
	studentID, ok := parseOptionalPositiveQueryInt64(c, "student_id")
	if !ok {
		return
	}

	p := utils.ParsePagination(c)
	data, err := h.service.List(c.Request.Context(), role, userID, classID, studentID, c.Query("date"), p)
	if err != nil {
		handleDomainError(c, err, "failed to list attendance")
		return
	}

	utils.Success(c, http.StatusOK, data, "Attendance fetched successfully")
}

func (h *AttendanceHandler) MyReport(c *gin.Context) {
	userID, _, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	report, err := h.service.GetMyReport(c.Request.Context(), userID, c.Query("from"), c.Query("to"))
	if err != nil {
		handleDomainError(c, err, "failed to fetch attendance report")
		return
	}

	utils.Success(c, http.StatusOK, report, "Attendance report fetched successfully")
}

func (h *AttendanceHandler) StudentReport(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	studentID, ok := parseIDParam(c, "studentId")
	if !ok {
		return
	}

	report, err := h.service.GetStudentReport(c.Request.Context(), role, userID, studentID, c.Query("from"), c.Query("to"))
	if err != nil {
		handleDomainError(c, err, "failed to fetch student attendance report")
		return
	}

	utils.Success(c, http.StatusOK, report, "Student attendance report fetched successfully")
}

func (h *AttendanceHandler) ClassReport(c *gin.Context) {
	userID, role, ok := getContextAuth(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	classID, ok := parseIDParam(c, "classId")
	if !ok {
		return
	}

	report, err := h.service.GetClassReport(c.Request.Context(), role, userID, classID, c.Query("from"), c.Query("to"))
	if err != nil {
		handleDomainError(c, err, "failed to fetch class attendance report")
		return
	}

	utils.Success(c, http.StatusOK, report, "Class attendance report fetched successfully")
}
