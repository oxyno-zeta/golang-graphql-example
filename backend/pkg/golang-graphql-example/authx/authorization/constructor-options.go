package authorization

import opaconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization/models/config"

// Option configures the OPA authorization service.
type Option func(*service)

// WithConfigProvider supplies the current OPA settings on each authorization check.
// A nil configuration skips optional policy checks made through IsAuthorized.
func WithConfigProvider(provider func() *opaconfigmodels.OPAServerAuthorization) Option {
	return func(svc *service) {
		svc.ConfigProvider = provider
	}
}
