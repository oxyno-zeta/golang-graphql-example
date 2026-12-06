package authentication

import (
	"regexp"

	"emperror.dev/errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

//go:generate mockgen -destination=./mocks/mock_Service.go -package=mocks github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication Service
type Service interface {
	// Middleware will redirect authentication to basic auth or OIDC depending on request path and resources declared.
	Middleware(unauthorizedPathRegexList []*regexp.Regexp) gin.HandlerFunc
	// OIDCEndpoints will set OpenID Connect endpoints for authentication and callback.
	OIDCEndpoints(router gin.IRouter) error
}

var validateOptions = validator.New()

// NewService validates the required options and creates an OIDC authentication service.
func NewService(opts ...Option) (Service, error) {
	svc := &service{}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("OIDC authentication option must not be nil")
		}

		opt(svc)
	}

	if err := validateOptions.Struct(svc); err != nil {
		return nil, errors.Wrap(err, "invalid OIDC authentication options")
	}

	return svc, nil
}
