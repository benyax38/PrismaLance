package zitadel

import (
	"context"

	"tendersecure/internal/domain"

	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

type Verifier struct {
	authz *authorization.Authorizer[*oauth.IntrospectionContext]
}

func New(ctx context.Context, host, insecurePort, keyPath string) (*Verifier, error) {
	var opts []zitadel.Option
	if insecurePort != "" {
		opts = append(opts, zitadel.WithInsecure(insecurePort))
	}
	a, err := authorization.New(ctx, zitadel.New(host, opts...), oauth.DefaultAuthorization(keyPath))
	if err != nil {
		return nil, err
	}
	return &Verifier{a}, nil
}

// header es el "Bearer xxx" completo
func (v *Verifier) Verify(ctx context.Context, header string) (domain.Principal, error) {
	ac, err := v.authz.CheckAuthorization(ctx, header)
	if err != nil {
		return domain.Principal{}, err
	}
	p := domain.Principal{UserID: ac.UserID(), OrgID: ac.OrganizationID()}
	for _, r := range domain.AllRoles {
		if ac.IsGrantedRole(string(r)) {
			p.Roles = append(p.Roles, r)
		}
	}
	return p, nil
}
