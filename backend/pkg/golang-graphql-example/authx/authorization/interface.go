package authorization

import (
	"context"

	"emperror.dev/errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

//go:generate mockgen -destination=./mocks/mock_Service.go -package=mocks github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authorization Service
type Service interface {
	// Http middleware
	Middleware() gin.HandlerFunc
	// Check if it is authorized
	IsAuthorized(ctx context.Context, action, resource string) (bool, error)
	// Check authorized and fail if not authorized
	CheckAuthorized(ctx context.Context, action, resource string) error
}

var validateOptions = validator.New()

// NewService validates the required options and creates an OPA authorization service.
func NewService(opts ...Option) (Service, error) {
	svc := &service{}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("OPA authorization option must not be nil")
		}

		opt(svc)
	}

	if err := validateOptions.Struct(svc); err != nil {
		return nil, errors.Wrap(err, "invalid OPA authorization options")
	}

	return svc, nil
}
