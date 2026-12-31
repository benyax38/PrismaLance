package handler

import (
	"errors"
	"net/http"

	"tendersecure/internal/modules/identidad/domain"
	"tendersecure/internal/modules/identidad/dto"
	"tendersecure/internal/modules/identidad/service"

	"github.com/gin-gonic/gin"
)

type IdentidadHandler struct {
	s *service.IdentidadService
}

func NewIdentidadHandler(s *service.IdentidadService) *IdentidadHandler {
	return &IdentidadHandler{s: s}
}

func (h *IdentidadHandler) Register(c *gin.Context) {
	var in dto.RegisterRequest
	if c.ShouldBindJSON(&in) != nil || in.Email == "" || len(in.Password) < 8 || in.FirstName == "" || in.LastName == "" || in.OrganizationName == "" || in.OrganizationRUT == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid registration data"})
		return
	}
	u, e := h.s.Register(c.Request.Context(), in.Email, in.Password, in.FirstName, in.LastName, in.OrganizationName, in.OrganizationRUT)
	if e != nil {
		c.JSON(http.StatusConflict, gin.H{"error": e.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": u})
}

func (h *IdentidadHandler) Login(c *gin.Context) {
	var in dto.LoginRequest
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}
	u, t, e := h.s.Login(c.Request.Context(), in.Email, in.Password)
	if e != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u, "token": t})
}

func (h *IdentidadHandler) ListUsers(c *gin.Context) {
	users, err := h.s.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	res := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		res = append(res, toUserResponse(u))
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": res})
}

func (h *IdentidadHandler) GetUserByID(c *gin.Context) {
	user, err := h.s.GetUserByID(c.Request.Context(), c.Param("id"))
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	default:
		c.JSON(http.StatusOK, gin.H{"usuario": toUserResponse(user)})
	}
}

func (h *IdentidadHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func toUserResponse(user domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		CompanyID: user.CompanyID,
	}
}
