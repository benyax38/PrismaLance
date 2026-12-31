package middlewares

import (
	"context"
	"net/http"

	"tendersecure/internal/domain"

	"github.com/gin-gonic/gin"
)

type Verifier interface {
	Verify(ctx context.Context, header string) (domain.Principal, error)
}

func Require(v Verifier, perm domain.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := v.Verify(c.Request.Context(), c.GetHeader("Authorization"))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
			return
		}
		if !p.Can(perm) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "sin permiso"})
			return
		}
		c.Request = c.Request.WithContext(domain.WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}
