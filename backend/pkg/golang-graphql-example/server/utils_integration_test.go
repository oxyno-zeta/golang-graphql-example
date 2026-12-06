//go:build integration

package server

import (
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

// Generate metrics instance
var metricsCtx = metrics.NewService()

var integrationTestsCfg *config.Config = &config.Config{
	Server:  &config.ServerConfig{},
	Log:     &config.LogConfig{Level: "debug", Format: "human"},
	Tracing: &tracingconfigmodels.TracingConfig{Enabled: false},
	OIDCAuthentication: &config.OIDCAuthConfig{
		ClientID:          "client-without-secret",
		StateLifetime:     config.DefaultOIDCStateLifetime,
		IssuerURL:         "http://localhost:8088/auth/realms/integration",
		RedirectURL:       "http://localhost:8080/",
		LogoutRedirectURL: "http://localhost:8080/",
		EmailVerified:     true,
		Scopes:            config.DefaultOIDCScopes,
		CookieName:        config.DefaultCookieName,
	},
	LockDistributor: &lockdistributorconfigmodels.LockDistributorConfig{
		TableName:          lockdistributorconfigmodels.DefaultLockDistributorTableName,
		LeaseDuration:      lockdistributorconfigmodels.DefaultLockDistributorLeaseDuration,
		HeartbeatFrequency: lockdistributorconfigmodels.DefaultLockDistributionHeartbeatFrequency,
	},
	Database: &databaseconfigmodels.DatabaseConfig{
		Driver: config.DefaultDatabaseDriver,
		ConnectionURL: &credentials.Config{
			Value: "host=localhost port=5432 user=postgres dbname=postgres-integration password=postgres sslmode=disable",
		},
	},
}
