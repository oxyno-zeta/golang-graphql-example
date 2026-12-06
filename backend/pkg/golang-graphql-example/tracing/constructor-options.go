package tracing

import tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"

// Option configures a tracing service.
type Option func(*service)

// WithConfigProvider supplies the current tracing configuration on each initialization or reload.
// A nil configuration disables exporting.
func WithConfigProvider(provider func() *tracingconfigmodels.TracingConfig) Option {
	return func(svc *service) {
		svc.ConfigProvider = provider
	}
}
