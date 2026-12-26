package service

import (
	"strings"
	"testing"
)

func TestServicePackage(t *testing.T) {
	if normalizeEmail(" A@B.CL ") != "a@b.cl" {
		t.Fatal("email normalization failed")
	}
}
func normalizeEmail(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
