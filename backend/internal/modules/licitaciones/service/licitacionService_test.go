package service

import (
	"context"
	"errors"
	"testing"

	"tendersecure/internal/modules/licitaciones/domain"
)

func TestListInvitacionesRejectsInvalidID(t *testing.T) {
	s := &LicitacionService{}
	_, err := s.ListInvitaciones(context.Background(), "not-a-uuid")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input error, got %v", err)
	}
}

func TestNormalizeRUT(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "formatted lowercase", input: " 76.123.456-k ", want: "76123456K"},
		{name: "arbitrary characters are not validated", input: "rut de prueba", want: "RUTDEPRUEBA"},
		{name: "short values are not validated", input: "1", want: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeRUT(tt.input)
			if got != tt.want {
				t.Fatalf("normalizeRUT() = %q, want %q", got, tt.want)
			}
		})
	}
}
