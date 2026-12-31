package domain

import (
	"context"
	"slices"
)

type Principal struct {
	UserID, OrgID string
	Roles         []Role
}

func (p Principal) Can(perm Permission) bool {
	for _, r := range p.Roles {
		if slices.Contains(rolePerms[r], perm) {
			return true
		}
	}
	return false
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
