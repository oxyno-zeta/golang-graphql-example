package config

import (
	oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"
	opaconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization/models/config"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	smtpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/email/models/config"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	amqpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp/models/config"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

// DefaultLogLevel Default log level.
const DefaultLogLevel = "info"

// DefaultLogFormat Default Log format.
const DefaultLogFormat = "json"

// Default Database driver.
const DefaultDatabaseDriver = "POSTGRES"

// Config Configuration object.
type Config struct {
	Log                    *LogConfig                                         `mapstructure:"log"                    json:"log,omitempty"`
	Tracing                *tracingconfigmodels.TracingConfig                 `mapstructure:"tracing"                json:"tracing,omitempty"`
	Server                 *serverconfigmodels.ServerConfig                   `mapstructure:"server"                 json:"server,omitempty"`
	InternalServer         *serverconfigmodels.ServerConfig                   `mapstructure:"internalServer"         json:"internalServer,omitempty"`
	Database               *databaseconfigmodels.DatabaseConfig               `mapstructure:"database"               json:"database,omitempty"               validate:"required"`
	LockDistributor        *lockdistributorconfigmodels.LockDistributorConfig `mapstructure:"lockDistributor"        json:"lockDistributor,omitempty"        validate:"required"`
	OIDCAuthentication     *oidcconfigmodels.OIDCAuthConfig                   `mapstructure:"oidcAuthentication"     json:"oidcAuthentication,omitempty"`
	OPAServerAuthorization *opaconfigmodels.OPAServerAuthorization            `mapstructure:"opaServerAuthorization" json:"opaServerAuthorization,omitempty"`
	SMTP                   *smtpconfigmodels.SMTPConfig                       `mapstructure:"smtp"                   json:"smtp,omitempty"                   validate:"omitempty"`
	AMQP                   *amqpconfigmodels.AMQPConfig                       `mapstructure:"amqp"                   json:"amqp,omitempty"                   validate:"omitempty"`
}

// LogConfig Log configuration.
type LogConfig struct {
	Level    string `mapstructure:"level"    validate:"required" json:"level,omitempty"`
	Format   string `mapstructure:"format"   validate:"required" json:"format,omitempty"`
	FilePath string `mapstructure:"filePath"                     json:"filePath,omitempty"`
}
