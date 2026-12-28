// Package databaseconfigmodels defines the configuration for database connections.
package databaseconfigmodels

import "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"

// DefaultDatabaseDriver is the default database driver selector.
const DefaultDatabaseDriver = "POSTGRES"

// DatabaseConfig Database configuration.
type DatabaseConfig struct {
	ConnectionURL                    *credentials.Config   `mapstructure:"connectionUrl"                    validate:"required"                       json:"connectionUrl,omitempty"`
	Driver                           string                `mapstructure:"driver"                           validate:"required,oneof=POSTGRES SQLITE" json:"driver,omitempty"`
	SQLConnectionMaxLifetimeDuration string                `mapstructure:"sqlConnectionMaxLifetimeDuration"                                           json:"sqlConnectionMaxLifetimeDuration,omitempty"`
	ReplicaConnectionURLs            []*credentials.Config `mapstructure:"replicaConnectionUrls"                                                      json:"replicaConnectionUrls,omitempty"`
	SQLMaxIdleConnections            int                   `mapstructure:"sqlMaxIdleConnections"                                                      json:"sqlMaxIdleConnections,omitempty"`
	SQLMaxOpenConnections            int                   `mapstructure:"sqlMaxOpenConnections"                                                      json:"sqlMaxOpenConnections,omitempty"`
	DisableForeignKeyWhenMigrating   bool                  `mapstructure:"disableForeignKeyWhenMigrating"                                             json:"disableForeignKeyWhenMigrating,omitempty"`
	AllowGlobalUpdate                bool                  `mapstructure:"allowGlobalUpdate"                                                          json:"allowGlobalUpdate,omitempty"`
	PrepareStatement                 bool                  `mapstructure:"prepareStatement"                                                           json:"prepareStatement,omitempty"`
}
