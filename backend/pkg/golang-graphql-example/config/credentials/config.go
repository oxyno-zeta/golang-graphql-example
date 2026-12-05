// Package credentials defines shared credential configuration.
package credentials

// Config describes how a credential is loaded and stores its resolved value.
type Config struct {
	Path  string `mapstructure:"path"  validate:"required_without_all=Env Value"  json:"path,omitempty"`
	Env   string `mapstructure:"env"   validate:"required_without_all=Path Value" json:"env,omitempty"`
	Value string `mapstructure:"value" validate:"required"                        json:"-"` // Ignore this key in json marshal
}
