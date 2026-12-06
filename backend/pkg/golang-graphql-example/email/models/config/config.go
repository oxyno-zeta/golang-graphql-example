// Package smtpconfigmodels defines the configuration for SMTP email delivery.
package smtpconfigmodels

import (
	"time"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"
)

const (
	CfgEncryptionNone        = "NONE"
	CfgEncryptionTLS         = "TLS"
	CfgEncryptionSSL         = "SSL"
	CfgAuthenticationPlain   = "PLAIN"
	CfgAuthenticationLogin   = "LOGIN"
	CfgAuthenticationCRAMMD5 = "CRAM-MD5"
	CfgDefaultTimeout        = 10 * time.Second
)

// SMTPConfig SMTP Configuration.
type SMTPConfig struct {
	Username           *credentials.Config `mapstructure:"username"           json:"username,omitempty"`
	Password           *credentials.Config `mapstructure:"password"           json:"password,omitempty"`
	Host               string              `mapstructure:"host"               json:"host,omitempty"               validation:"fqdn,required"`
	Encryption         string              `mapstructure:"encryption"         json:"encryption,omitempty"         validation:"omitempty,oneof=NONE TLS SSL"`
	AuthenticationType string              `mapstructure:"authenticationType" json:"authenticationType,omitempty" validation:"omitempty,oneof=PLAIN LOGIN CRAM-MD5"`
	ConnectTimeout     string              `mapstructure:"connectTimeout"     json:"connectTimeout,omitempty"`
	SendTimeout        string              `mapstructure:"sendTimeout"        json:"sendTimeout,omitempty"`
	Port               int                 `mapstructure:"port"               json:"port,omitempty"               validation:"gt=0,required"`
	KeepAlive          bool                `mapstructure:"keepAlive"          json:"keepAlive,omitempty"`
	TLSSkipVerify      bool                `mapstructure:"tlsSkipVerify"      json:"tlsSkipVerify,omitempty"`
}
