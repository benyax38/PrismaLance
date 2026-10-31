package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"tendersecure/internal/storage"
)

type HealthHandler struct {
	DB      *pgxpool.Pool
	Storage *storage.Storage
}

func (h *HealthHandler) Get(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	checks := map[string]any{"database": "ok", "storage": "ok"}
	healthy := true
	if err := h.DB.Ping(ctx); err != nil {
		checks["database"] = err.Error()
		healthy = false
	}
	if err := h.Storage.Ping(ctx); err != nil {
		checks["storage"] = err.Error()
		healthy = false
	}

	if !healthy {
		writeError(c, http.StatusServiceUnavailable, "UNHEALTHY", "Algún componente no responde", checks)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "checks": checks})
}
