// Package opaconfigmodels defines configuration for OPA authorization.
package opaconfigmodels

// OPAServerAuthorization OPA Server authorization.
type OPAServerAuthorization struct {
	Tags map[string]string `mapstructure:"tags" json:"tags,omitempty"`
	URL  string            `mapstructure:"url"  json:"url,omitempty"  validate:"required,url"`
}
