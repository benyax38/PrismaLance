package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tendersecure/internal/modules/licitaciones/domain"

	"github.com/gin-gonic/gin"
)

func TestWriteInvitationErrUsesActionableMessages(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name            string
		err             error
		wantStatus      int
		wantMessagePart string
	}{
		{
			name:            "invalid input detail",
			err:             fmt.Errorf("%w: rut_proveedor es obligatorio", domain.ErrInvalidInput),
			wantStatus:      http.StatusBadRequest,
			wantMessagePart: "rut_proveedor es obligatorio",
		},
		{
			name:            "supplier not found",
			err:             domain.ErrSupplierNotFound,
			wantStatus:      http.StatusNotFound,
			wantMessagePart: "empresa proveedora activa",
		},
		{
			name:            "duplicate invitation",
			err:             domain.ErrConflict,
			wantStatus:      http.StatusConflict,
			wantMessagePart: "ya fue invitado",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)

			writeInvitationErr(ctx, tt.err)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, recorder.Code)
			}
			if !strings.Contains(recorder.Body.String(), tt.wantMessagePart) {
				t.Fatalf("expected response to contain %q, got %s", tt.wantMessagePart, recorder.Body.String())
			}
		})
	}
}
