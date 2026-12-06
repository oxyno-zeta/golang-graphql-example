// Package tracingconfigmodels defines the configuration for OpenTelemetry tracing.
package tracingconfigmodels

// Default tracing type.
const (
	DefaultTracingType  = TracingOtelHTTPType
	TracingOtelHTTPType = "OTEL_HTTP"
)

// Default tracing sampler type.
const (
	TracingSamplerAlwaysOff = "ALWAYS_OFF"
	TracingSamplerAlwaysOn  = "ALWAYS_ON"
	TracingSamplerRatio     = "RATIO"
)

// TracingConfig represents the Tracing configuration structure.
type TracingConfig struct {
	FixedTags    map[string]string      `mapstructure:"fixedTags"    json:"fixedTags,omitempty"`
	OtelHTTP     *TracingOtelHTTPConfig `mapstructure:"otelHttp"     json:"otelHttp,omitempty"     validate:"required_if=Type OTEL_HTTP Enabled true"`
	SamplerCfg   *TracingSamplerConfig  `mapstructure:"samplerCfg"   json:"samplerCfg,omitempty"`
	SamplerType  string                 `mapstructure:"samplerType"  json:"samplerType,omitempty"  validate:"omitempty,oneof=ALWAYS_OFF ALWAYS_ON RATIO"`
	Type         string                 `mapstructure:"type"         json:"type,omitempty"         validate:"oneof=OTEL_HTTP"`
	MaxQueueSize int                    `mapstructure:"maxQueueSize" json:"maxQueueSize,omitempty" validate:"omitempty,gte=0"`
	MaxBatchSize int                    `mapstructure:"maxBatchSize" json:"maxBatchSize,omitempty" validate:"omitempty,gte=0"`
	Enabled      bool                   `mapstructure:"enabled"      json:"enabled,omitempty"`
}

// TracingSamplerConfig Tracing Sampler configuration.
type TracingSamplerConfig struct {
	RatioCfg *TracingRatioSamplerConfig `mapstructure:"ratioCfg" json:"ratioCfg,omitempty"`
}

// TracingRatioSamplerConfig Tracing Ratio Sampler configuration.
type TracingRatioSamplerConfig struct {
	Ratio float64 `mapstructure:"ratio" validate:"required,gte=0" json:"ratio,omitempty"`
}

// TracingOtelHTTPConfig represents the OTEL HTTP configuration structure.
type TracingOtelHTTPConfig struct {
	ServerURL     string            `mapstructure:"serverUrl" validate:"required,http_url" json:"serverUrl,omitempty"`
	Headers       map[string]string `mapstructure:"headers"                                json:"headers,omitempty"`
	TimeoutString string            `mapstructure:"timeout"                                json:"timeoutString,omitempty"`
}
