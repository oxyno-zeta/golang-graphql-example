// Package oidcconfigmodels defines configuration for OpenID Connect authentication.
package oidcconfigmodels

import (
	"time"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"
)

// DefaultOIDCScopes Default OIDC scopes.
var DefaultOIDCScopes = []string{"openid", "email", "profile"}

// Default cookie name.
const DefaultCookieName = "oidc"

// DefaultOIDCStateLifetime is the maximum duration of an OIDC login attempt.
const DefaultOIDCStateLifetime = 10 * time.Minute

// OIDCAuthConfig OpenID Connect authentication configurations.
type OIDCAuthConfig struct {
	ClientSecret      *credentials.Config `mapstructure:"clientSecret"      validate:"omitempty"      json:"clientSecret,omitempty"`
	ClientID          string              `mapstructure:"clientId"          validate:"required"       json:"clientId,omitempty"`
	IssuerURL         string              `mapstructure:"issuerUrl"         validate:"required,url"   json:"issuerUrl,omitempty"`
	RedirectURL       string              `mapstructure:"redirectUrl"       validate:"required,url"   json:"redirectUrl,omitempty"`
	LogoutRedirectURL string              `mapstructure:"logoutRedirectUrl" validate:"omitempty,url"  json:"logoutRedirectUrl,omitempty"`
	StateLifetime     time.Duration       `mapstructure:"stateLifetime"     validate:"gte=1000000000" json:"stateLifetime,omitempty"`
	CookieName        string              `mapstructure:"cookieName"                                  json:"cookieName,omitempty"`
	Scopes            []string            `mapstructure:"scopes"                                      json:"scopes,omitempty"`
	EmailVerified     bool                `mapstructure:"emailVerified"                               json:"emailVerified,omitempty"`
	CookieSecure      bool                `mapstructure:"cookieSecure"                                json:"cookieSecure,omitempty"`
}
