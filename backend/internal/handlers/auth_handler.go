package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/middleware"
	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// AuthHandler handles HTTP endpoints for authentication and profile access.
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidCredentials):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrAccountDisabled):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to process login")
		}
		return
	}

	utils.Success(c, http.StatusOK, resp, "Login successful")
}

// Register handles POST /api/v1/auth/register (admin only).
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRole):
			utils.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, repository.ErrEmailExists):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to create user")
		}
		return
	}

	utils.Success(c, http.StatusCreated, user, "User created successfully")
}

// Me handles GET /api/v1/auth/me.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := getContextUserID(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.authService.GetMe(c.Request.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrAccountDisabled):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to fetch profile")
		}
		return
	}

	utils.Success(c, http.StatusOK, user, "Profile fetched successfully")
}

// ChangePassword handles PUT /api/v1/auth/change-password.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := getContextUserID(c)
	if !ok {
		utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	err := h.authService.ChangePassword(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSamePassword):
			utils.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, services.ErrWrongPassword):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrAccountDisabled):
			utils.Error(c, http.StatusForbidden, err.Error())
		case errors.Is(err, repository.ErrUserNotFound):
			utils.Error(c, http.StatusNotFound, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to change password")
		}
		return
	}

	utils.Success(c, http.StatusOK, nil, "Password changed successfully")
}

func getContextUserID(c *gin.Context) (int64, bool) {
	val, exists := c.Get(middleware.ContextUserID)
	if !exists {
		return 0, false
	}
	userID, ok := val.(int64)
	return userID, ok
}

// StudentAuthHandler handles the roll number login for students.
type StudentAuthHandler struct {
	service *services.StudentAuthService
}

// NewStudentAuthHandler creates a new StudentAuthHandler.
func NewStudentAuthHandler(service *services.StudentAuthService) *StudentAuthHandler {
	return &StudentAuthHandler{service: service}
}

// Login handles POST /api/v1/auth/student-login.
func (h *StudentAuthHandler) Login(c *gin.Context) {
	var req models.StudentLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	resp, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRollLogin):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrAccountDisabled):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to process login")
		}
		return
	}

	utils.Success(c, http.StatusOK, resp, "Login successful")
}
