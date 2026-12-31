package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"tendersecure/internal/modules/identidad/domain"
)

func TestServicePackage(t *testing.T) {
	if normalizeEmail(" A@B.CL ") != "a@b.cl" {
		t.Fatal("email normalization failed")
	}
}

func TestGetUserByIDRejectsInvalidID(t *testing.T) {
	s := &IdentidadService{}
	_, err := s.GetUserByID(context.Background(), "not-a-uuid")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input error, got %v", err)
	}
}

func normalizeEmail(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
