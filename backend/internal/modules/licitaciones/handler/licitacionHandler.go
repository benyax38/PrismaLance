package handler

import (
	"errors"
	"net/http"

	"tendersecure/internal/modules/licitaciones/domain"
	"tendersecure/internal/modules/licitaciones/dto"
	"tendersecure/internal/modules/licitaciones/service"

	"github.com/gin-gonic/gin"
)

type LicitacionHandler struct {
	s *service.LicitacionService
}

func NewLicitacionHandler(s *service.LicitacionService) *LicitacionHandler {
	return &LicitacionHandler{s: s}
}

func (h *LicitacionHandler) Create(c *gin.Context) {
	var in dto.CrearLicitacionDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.Create(c.Request.Context(), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *LicitacionHandler) List(c *gin.Context) {
	res, err := h.s.List(c.Request.Context(), c.Query("empresa_mandante_id"), c.Query("empresa_proveedora_id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"licitaciones": res})
}

func (h *LicitacionHandler) GetDetalle(c *gin.Context) {
	res, err := h.s.GetDetalle(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *LicitacionHandler) UpdateDraft(c *gin.Context) {
	var in dto.ActualizarLicitacionDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.UpdateDraft(c.Request.Context(), c.Param("id"), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *LicitacionHandler) AddRequisito(c *gin.Context) {
	var in dto.CrearRequisitoDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.AddRequisito(c.Request.Context(), c.Param("id"), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *LicitacionHandler) InviteProveedor(c *gin.Context) {
	var in dto.InvitarProveedorDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.InviteProveedor(c.Request.Context(), c.Param("id"), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *LicitacionHandler) Publish(c *gin.Context) {
	res, err := h.s.Publish(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *LicitacionHandler) ChangeEstado(c *gin.Context) {
	var in dto.CambiarEstadoLicitacionDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.ChangeEstado(c.Request.Context(), c.Param("id"), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *LicitacionHandler) RespondInvitacion(c *gin.Context) {
	var in dto.ResponderInvitacionDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	res, err := h.s.RespondInvitacion(c.Request.Context(), c.Param("id"), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidState), errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
