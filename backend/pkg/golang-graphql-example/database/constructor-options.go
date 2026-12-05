package database

import (
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
)

// Option configures a database handle.
type Option func(*sqldb)

// WithConfigProvider supplies the current database configuration whenever a connection is opened.
// Connect and Reconnect each call it once.
func WithConfigProvider(provider func() *databaseconfigmodels.DatabaseConfig) Option {
	return func(db *sqldb) {
		db.ConfigProvider = provider
	}
}

// WithConnectionName sets the connection name used by metrics.
func WithConnectionName(name string) Option {
	return func(db *sqldb) {
		db.ConnectionName = name
	}
}

// WithLogger sets the logger used for connections and GORM.
func WithLogger(logger log.Logger) Option {
	return func(db *sqldb) {
		db.Logger = logger
	}
}

// WithMetricsService enables GORM metrics.
func WithMetricsService(service metrics.Service) Option {
	return func(db *sqldb) {
		db.MetricsService = service
	}
}

// WithTracingService enables GORM tracing.
func WithTracingService(service tracing.Service) Option {
	return func(db *sqldb) {
		db.TracingService = service
	}
}
