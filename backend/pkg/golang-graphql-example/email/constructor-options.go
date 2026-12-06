package email

import (
	smtpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/email/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
)

// Option configures the email service.
type Option func(*service)

// WithConfigProvider supplies the current SMTP settings on each initialization or reload.
// A nil configuration disables SMTP delivery.
func WithConfigProvider(provider func() *smtpconfigmodels.SMTPConfig) Option {
	return func(svc *service) {
		svc.ConfigProvider = provider
	}
}

// WithLogger supplies the logger used by the email service.
func WithLogger(logger log.Logger) Option {
	return func(svc *service) {
		svc.Logger = logger
	}
}
