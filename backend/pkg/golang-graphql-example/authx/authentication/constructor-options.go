package authentication

import oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"

// Option configures the OIDC authentication service.
type Option func(*service)

// WithConfigProvider supplies OIDC settings when endpoints are registered and on each middleware request.
func WithConfigProvider(provider func() *oidcconfigmodels.OIDCAuthConfig) Option {
	return func(svc *service) {
		svc.ConfigProvider = provider
	}
}
