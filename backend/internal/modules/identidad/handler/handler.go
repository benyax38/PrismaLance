package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"tendersecure/internal/modules/identidad/service"
)

type Handler struct{ s *service.Service }

func New(s *service.Service) *Handler { return &Handler{s} }
func (h *Handler) Register(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
		Password string `json:"password"`
		FirstName string `json:"first_name"`
		LastName string `json:"last_name"`
		OrganizationName string `json:"organization_name"`
		OrganizationRUT string `json:"organization_rut"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Email == "" || len(in.Password) < 8 || in.FirstName == "" || in.LastName == "" || in.OrganizationName == "" || in.OrganizationRUT == "" {
		c.JSON(400, gin.H{"error": "invalid registration data"})
		return
	}
	u, e := h.s.Register(c, in.Email, in.Password, in.FirstName, in.LastName, in.OrganizationName, in.OrganizationRUT)
	if e != nil {
		c.JSON(409, gin.H{"error": e.Error()})
		return
	}
	c.JSON(201, gin.H{"user": u})
}
func (h *Handler) Login(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "email and password are required"})
		return
	}
	u, t, e := h.s.Login(c, in.Email, in.Password)
	if e != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(200, gin.H{"user": u, "token": t})
}
func (h *Handler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
