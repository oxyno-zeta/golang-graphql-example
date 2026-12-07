//go:build unit

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"

	oidcconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication/models/config"
	opaconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization/models/config"
	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
)

func Test_loadBusinessDefaultValues(t *testing.T) {
	type args struct {
		out *Config
	}
	tests := []struct {
		name        string
		args        args
		wantErr     bool
		expectedCfg *Config
	}{
		{
			name: "Empty",
			args: args{out: &Config{}},
			expectedCfg: &Config{
				Tracing: &tracingconfigmodels.TracingConfig{Enabled: false},
			},
		},
		{
			name: "oidc",
			args: args{
				out: &Config{
					OIDCAuthentication: &oidcconfigmodels.OIDCAuthConfig{},
				},
			},
			expectedCfg: &Config{
				Tracing: &tracingconfigmodels.TracingConfig{Enabled: false},
				OIDCAuthentication: &oidcconfigmodels.OIDCAuthConfig{
					StateLifetime: oidcconfigmodels.DefaultOIDCStateLifetime,
					Scopes:        oidcconfigmodels.DefaultOIDCScopes,
					CookieName:    oidcconfigmodels.DefaultCookieName,
				},
			},
		},
		{
			name: "opa",
			args: args{
				out: &Config{
					OPAServerAuthorization: &opaconfigmodels.OPAServerAuthorization{},
				},
			},
			expectedCfg: &Config{
				Tracing: &tracingconfigmodels.TracingConfig{Enabled: false},
				OPAServerAuthorization: &opaconfigmodels.OPAServerAuthorization{
					Tags: map[string]string{},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := loadBusinessDefaultValues(tt.args.out); (err != nil) != tt.wantErr {
				t.Errorf("loadBusinessDefaultValues() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			assert.Equal(t, tt.expectedCfg, tt.args.out)
		})
	}
}
