// Package handlers traduce HTTP a casos de uso. No contiene reglas de negocio.
package handlers

import (
	"github.com/gin-gonic/gin"

	"tendersecure/internal/middlewares"
)

// writeError responde con el formato de error definido en Architecture.md §10.
func writeError(c *gin.Context, status int, code, message string, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":       code,
			"message":    message,
			"details":    details,
			"request_id": c.GetString(middlewares.RequestIDKey),
		},
	})
}
