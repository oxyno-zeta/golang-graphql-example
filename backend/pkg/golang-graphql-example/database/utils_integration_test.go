//go:build integration

package database_test

import (
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

// Generate metrics instance
var metricsCtx = metrics.NewService()

var integrationTestsCfg *config.Config = &config.Config{
	Server:  &serverconfigmodels.ServerConfig{},
	Log:     &config.LogConfig{Level: "debug", Format: "human"},
	Tracing: &tracingconfigmodels.TracingConfig{Enabled: false},
	Database: &databaseconfigmodels.DatabaseConfig{
		Driver: databaseconfigmodels.DefaultDatabaseDriver,
		ConnectionURL: &credentials.Config{
			Value: "host=localhost port=5432 user=postgres dbname=postgres-integration password=postgres sslmode=disable",
		},
	},
}
