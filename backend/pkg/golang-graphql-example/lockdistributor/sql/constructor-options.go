package sqllockdistributor

import (
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
)

// Option configures the lock distributor.
type Option func(*service)

// WithConfigProvider supplies the current lock settings on each initialization or reload.
func WithConfigProvider(provider func() *lockdistributorconfigmodels.LockDistributorConfig) Option {
	return func(svc *service) {
		svc.ConfigProvider = provider
	}
}

// WithDatabase supplies the database used for locks.
func WithDatabase(db database.DB) Option {
	return func(svc *service) {
		svc.Database = db
	}
}

// WithLogger supplies the logger used by the lock distributor.
func WithLogger(logger log.Logger) Option {
	return func(svc *service) {
		svc.Logger = logger
	}
}
