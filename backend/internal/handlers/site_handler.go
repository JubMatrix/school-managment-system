package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// SiteHandler handles the public website endpoints and the admin inbox.
type SiteHandler struct {
	service *services.SiteService
}

// NewSiteHandler creates a new SiteHandler.
func NewSiteHandler(service *services.SiteService) *SiteHandler {
	return &SiteHandler{service: service}
}

func (h *SiteHandler) Overview(c *gin.Context) {
	data, err := h.service.Overview(c.Request.Context())
	if err != nil {
		handleDomainError(c, err, "failed to load overview")
		return
	}
	utils.Success(c, http.StatusOK, data, "Overview fetched successfully")
}

func (h *SiteHandler) Teachers(c *gin.Context) {
	data, err := h.service.Teachers(c.Request.Context())
	if err != nil {
		handleDomainError(c, err, "failed to load teachers")
		return
	}
	utils.Success(c, http.StatusOK, data, "Teachers fetched successfully")
}

func (h *SiteHandler) AddVisitor(c *gin.Context) {
	n, err := h.service.AddVisitor(c.Request.Context())
	if err != nil {
		handleDomainError(c, err, "failed to count visit")
		return
	}
	utils.Success(c, http.StatusOK, gin.H{"visitors": n}, "Visit counted")
}

func (h *SiteHandler) CreateAdmission(c *gin.Context) {
	var req models.AdmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "please fill in the student name, class, guardian name and a valid phone number")
		return
	}
	a, err := h.service.CreateAdmission(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to send admission enquiry")
		return
	}
	utils.Success(c, http.StatusCreated, a, "Thank you! The school office will call you soon.")
}

func (h *SiteHandler) CreateMessage(c *gin.Context) {
	var req models.ContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "please fill in your name, a subject and a message (at least 5 letters)")
		return
	}
	m, err := h.service.CreateMessage(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err, "failed to send message")
		return
	}
	utils.Success(c, http.StatusCreated, m, "Message sent. Thank you for contacting us.")
}

func (h *SiteHandler) Admissions(c *gin.Context) {
	data, err := h.service.Admissions(c.Request.Context(), utils.ParsePagination(c))
	if err != nil {
		handleDomainError(c, err, "failed to list admission enquiries")
		return
	}
	utils.Success(c, http.StatusOK, data, "Admission enquiries fetched successfully")
}

func (h *SiteHandler) Messages(c *gin.Context) {
	data, err := h.service.Messages(c.Request.Context(), utils.ParsePagination(c))
	if err != nil {
		handleDomainError(c, err, "failed to list messages")
		return
	}
	utils.Success(c, http.StatusOK, data, "Messages fetched successfully")
}

func (h *SiteHandler) DeleteAdmission(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteAdmission(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete enquiry")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Enquiry deleted")
}

func (h *SiteHandler) DeleteMessage(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteMessage(c.Request.Context(), id); err != nil {
		handleDomainError(c, err, "failed to delete message")
		return
	}
	utils.Success(c, http.StatusOK, nil, "Message deleted")
}
