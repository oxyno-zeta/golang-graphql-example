package config

import (
	"github.com/spf13/viper"

	oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

func (*managerimpl) loadDefaultConfigurationValues(vip *viper.Viper) {
	// Load default configuration
	vip.SetDefault("log.level", DefaultLogLevel)
	vip.SetDefault("log.format", DefaultLogFormat)
	vip.SetDefault("server.port", serverconfigmodels.DefaultPort)
	vip.SetDefault("internalServer.port", serverconfigmodels.DefaultInternalPort)
	vip.SetDefault("database.driver", databaseconfigmodels.DefaultDatabaseDriver)
	vip.SetDefault("lockDistributor.tableName", lockdistributorconfigmodels.DefaultLockDistributorTableName)
	vip.SetDefault("lockDistributor.leaseDuration", lockdistributorconfigmodels.DefaultLockDistributorLeaseDuration)
	vip.SetDefault("lockDistributor.heartbeatFrequency", lockdistributorconfigmodels.DefaultLockDistributionHeartbeatFrequency)
	vip.SetDefault("tracing.type", tracingconfigmodels.DefaultTracingType)
}

// Load default values based on business rules.
func loadBusinessDefaultValues(out *Config) error {
	// Load default oidc configurations
	if out.OIDCAuthentication != nil {
		if out.OIDCAuthentication.StateLifetime == 0 {
			out.OIDCAuthentication.StateLifetime = oidcconfigmodels.DefaultOIDCStateLifetime
		}
		// Add default scopes
		if out.OIDCAuthentication.Scopes == nil {
			out.OIDCAuthentication.Scopes = oidcconfigmodels.DefaultOIDCScopes
		}
		// Add default cookie name
		if out.OIDCAuthentication.CookieName == "" {
			out.OIDCAuthentication.CookieName = oidcconfigmodels.DefaultCookieName
		}
	}

	// Load default tags for opa authorization
	if out.OPAServerAuthorization != nil && out.OPAServerAuthorization.Tags == nil {
		out.OPAServerAuthorization.Tags = map[string]string{}
	}

	// Load default tracing configuration
	if out.Tracing == nil {
		out.Tracing = &tracingconfigmodels.TracingConfig{Enabled: false}
	}

	// TODO Load default values based on business rules
	return nil
}

func parseValues(_ *Config) error {
	// TODO make any parsing here
	// Default
	return nil
}
