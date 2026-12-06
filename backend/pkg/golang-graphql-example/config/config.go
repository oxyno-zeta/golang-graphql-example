package config

import (
	oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"
	databaseconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/database/models/config"
	smtpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/email/models/config"
	lockdistributorconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/lockdistributor/sql/models/config"
	amqpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp/models/config"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

// DefaultLogLevel Default log level.
const DefaultLogLevel = "info"

// DefaultLogFormat Default Log format.
const DefaultLogFormat = "json"

// DefaultPort Default port.
const DefaultPort = 8080

// DefaultInternalPort Default internal port.
const DefaultInternalPort = 9090

// Default Database driver.
const DefaultDatabaseDriver = "POSTGRES"

// Config Configuration object.
type Config struct {
	Log                    *LogConfig                                         `mapstructure:"log"                    json:"log,omitempty"`
	Tracing                *tracingconfigmodels.TracingConfig                 `mapstructure:"tracing"                json:"tracing,omitempty"`
	Server                 *ServerConfig                                      `mapstructure:"server"                 json:"server,omitempty"`
	InternalServer         *ServerConfig                                      `mapstructure:"internalServer"         json:"internalServer,omitempty"`
	Database               *databaseconfigmodels.DatabaseConfig               `mapstructure:"database"               json:"database,omitempty"               validate:"required"`
	LockDistributor        *lockdistributorconfigmodels.LockDistributorConfig `mapstructure:"lockDistributor"        json:"lockDistributor,omitempty"        validate:"required"`
	OIDCAuthentication     *oidcconfigmodels.OIDCAuthConfig                   `mapstructure:"oidcAuthentication"     json:"oidcAuthentication,omitempty"`
	OPAServerAuthorization *OPAServerAuthorization                            `mapstructure:"opaServerAuthorization" json:"opaServerAuthorization,omitempty"`
	SMTP                   *smtpconfigmodels.SMTPConfig                       `mapstructure:"smtp"                   json:"smtp,omitempty"                   validate:"omitempty"`
	AMQP                   *amqpconfigmodels.AMQPConfig                       `mapstructure:"amqp"                   json:"amqp,omitempty"                   validate:"omitempty"`
}

// OPAServerAuthorization OPA Server authorization.
type OPAServerAuthorization struct {
	Tags map[string]string `mapstructure:"tags" json:"tags,omitempty"`
	URL  string            `mapstructure:"url"  json:"url,omitempty"  validate:"required,url"`
}

// LogConfig Log configuration.
type LogConfig struct {
	Level    string `mapstructure:"level"    validate:"required" json:"level,omitempty"`
	Format   string `mapstructure:"format"   validate:"required" json:"format,omitempty"`
	FilePath string `mapstructure:"filePath"                     json:"filePath,omitempty"`
}

// ServerConfig Server configuration.
type ServerConfig struct {
	CORS                  *ServerCorsConfig     `mapstructure:"cors"                  validate:"omitempty" json:"cors,omitempty"`
	Compress              *ServerCompressConfig `mapstructure:"compress"                                   json:"compress,omitempty"`
	ListenAddr            string                `mapstructure:"listenAddr"                                 json:"listenAddr,omitempty"`
	Port                  int                   `mapstructure:"port"                  validate:"required"  json:"port,omitempty"`
	DisableGraphqlLogging bool                  `mapstructure:"disableGraphqlLogging"                      json:"disableGraphqlLogging,omitempty"`
}

// ServerCompressConfig Server compress configuration.
type ServerCompressConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty"`
}

// ServerCorsConfig Server CORS configuration.
type ServerCorsConfig struct {
	AllowCredentials        *bool    `mapstructure:"allowCredentials"        json:"allowCredentials,omitempty"`
	AllowWildcard           *bool    `mapstructure:"allowWildcard"           json:"allowWildcard,omitempty"`
	AllowBrowserExtensions  *bool    `mapstructure:"allowBrowserExtensions"  json:"allowBrowserExtensions,omitempty"`
	AllowWebSockets         *bool    `mapstructure:"allowWebSockets"         json:"allowWebSockets,omitempty"`
	AllowFiles              *bool    `mapstructure:"allowFiles"              json:"allowFiles,omitempty"`
	AllowAllOrigins         *bool    `mapstructure:"allowAllOrigins"         json:"allowAllOrigins,omitempty"`
	MaxAgeDuration          string   `mapstructure:"maxAgeDuration"          json:"maxAgeDuration,omitempty"`
	AllowOrigins            []string `mapstructure:"allowOrigins"            json:"allowOrigins,omitempty"`
	AllowMethods            []string `mapstructure:"allowMethods"            json:"allowMethods,omitempty"`
	AllowHeaders            []string `mapstructure:"allowHeaders"            json:"allowHeaders,omitempty"`
	ExposeHeaders           []string `mapstructure:"exposeHeaders"           json:"exposeHeaders,omitempty"`
	UseDefaultConfiguration bool     `mapstructure:"useDefaultConfiguration" json:"useDefaultConfiguration,omitempty"`
}
