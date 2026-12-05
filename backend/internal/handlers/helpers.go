package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/middleware"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

func getContextAuth(c *gin.Context) (int64, string, bool) {
	idVal, idOK := c.Get(middleware.ContextUserID)
	roleVal, roleOK := c.Get(middleware.ContextUserRole)
	if !idOK || !roleOK {
		return 0, "", false
	}
	userID, ok1 := idVal.(int64)
	role, ok2 := roleVal.(string)
	if !ok1 || !ok2 {
		return 0, "", false
	}
	return userID, role, true
}

func parseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		utils.Error(c, http.StatusBadRequest, "invalid "+name)
		return 0, false
	}
	return id, true
}

func parseOptionalPositiveQueryInt64(c *gin.Context, key string) (int64, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, true
	}
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || val <= 0 {
		utils.Error(c, http.StatusBadRequest, "invalid "+key)
		return 0, false
	}
	return val, true
}

func handleDomainError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		utils.Error(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrBadRef),
		errors.Is(err, repository.ErrMarkMismatch),
		errors.Is(err, repository.ErrMarksOverTotal):
		utils.Error(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbidden):
		utils.Error(c, http.StatusForbidden, err.Error())
	case errors.Is(err, repository.ErrClassNotFound),
		errors.Is(err, repository.ErrTeacherNotFound),
		errors.Is(err, repository.ErrSubjectNotFound),
		errors.Is(err, repository.ErrStudentNotFound),
		errors.Is(err, repository.ErrUserNotFound),
		errors.Is(err, repository.ErrExamNotFound),
		errors.Is(err, repository.ErrFeeNotFound),
		errors.Is(err, repository.ErrNoticeNotFound),
		errors.Is(err, repository.ErrNotFound):
		utils.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, repository.ErrClassExists),
		errors.Is(err, repository.ErrEmailExists),
		errors.Is(err, repository.ErrRollNoExists),
		errors.Is(err, repository.ErrClassInUse),
		errors.Is(err, repository.ErrTeacherInUse),
		errors.Is(err, repository.ErrSubjectInUse),
		errors.Is(err, repository.ErrStudentInUse),
		errors.Is(err, repository.ErrConflict),
		errors.Is(err, repository.ErrInUse):
		utils.Error(c, http.StatusConflict, err.Error())
	default:
		utils.Error(c, http.StatusInternalServerError, fallbackMsg)
	}
}
