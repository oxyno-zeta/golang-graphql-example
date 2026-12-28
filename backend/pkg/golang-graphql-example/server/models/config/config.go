// Package serverconfigmodels defines HTTP server configuration.
package serverconfigmodels

// DefaultPort Default port.
const DefaultPort = 8080

// DefaultInternalPort Default internal port.
const DefaultInternalPort = 9090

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
