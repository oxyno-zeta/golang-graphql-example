package server

import (
	"emperror.dev/errors"
	"github.com/go-playground/validator/v10"
	"github.com/microcosm-cc/bluemonday"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/authx/authentication"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/business"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	serverconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/server/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/signalhandler"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
)

type serverOptions struct {
	ConfigProvider         func() *serverconfigmodels.ServerConfig `validate:"required"`
	Logger                 log.Logger                              `validate:"required,nostructlevel"`
	MetricsService         metrics.Service                         `validate:"required,nostructlevel"`
	SignalHandlerService   signalhandler.Service                   `validate:"required,nostructlevel"`
	TracingService         tracing.Service                         `validate:"required,nostructlevel"`
	BusinessServices       *business.Services                      `validate:"required,nostructlevel"`
	AuthenticationService  authentication.Service                  `validate:"required,nostructlevel"`
	AuthenticationEnabled  func() bool                             `validate:"required"`
	ConfigSnapshotProvider func() any                              `validate:"required"`
}

// Option configures a public or internal HTTP server.
type Option func(*serverOptions)

// WithConfigProvider supplies the current HTTP server settings.
func WithConfigProvider(provider func() *serverconfigmodels.ServerConfig) Option {
	return func(opts *serverOptions) { opts.ConfigProvider = provider }
}

// WithLogger supplies the server logger.
func WithLogger(logger log.Logger) Option {
	return func(opts *serverOptions) { opts.Logger = logger }
}

// WithMetricsService supplies HTTP and GraphQL metrics.
func WithMetricsService(service metrics.Service) Option {
	return func(opts *serverOptions) { opts.MetricsService = service }
}

// WithSignalHandlerService supplies request and shutdown tracking.
func WithSignalHandlerService(service signalhandler.Service) Option {
	return func(opts *serverOptions) { opts.SignalHandlerService = service }
}

// WithTracingService supplies HTTP and GraphQL tracing for the public server.
func WithTracingService(service tracing.Service) Option {
	return func(opts *serverOptions) { opts.TracingService = service }
}

// WithBusinessServices supplies the services used by the public GraphQL server.
func WithBusinessServices(services *business.Services) Option {
	return func(opts *serverOptions) { opts.BusinessServices = services }
}

// WithAuthentication supplies the public authentication service and the check used when building routes.
func WithAuthentication(service authentication.Service, enabled func() bool) Option {
	return func(opts *serverOptions) {
		opts.AuthenticationService = service
		opts.AuthenticationEnabled = enabled
	}
}

// WithConfigSnapshotProvider supplies the JSON-safe application configuration for the internal /config endpoint.
func WithConfigSnapshotProvider(provider func() any) Option {
	return func(opts *serverOptions) { opts.ConfigSnapshotProvider = provider }
}

var validateOptions = validator.New()

// NewServer validates the public server options. Call GenerateServer to build its routes.
func NewServer(opts ...Option) (*Server, error) {
	options, err := applyOptions(opts)
	if err != nil {
		return nil, err
	}

	if err := validateOptions.StructExcept(options, "ConfigSnapshotProvider"); err != nil {
		return nil, errors.Wrap(err, "invalid public server options")
	}

	return &Server{
		serverOptions: options,
		ugcPolicy:     bluemonday.UGCPolicy(),
		strictPolicy:  bluemonday.StrictPolicy(),
	}, nil
}

// NewInternalServer validates the internal server options. Call GenerateServer to build its routes.
func NewInternalServer(opts ...Option) (*InternalServer, error) {
	options, err := applyOptions(opts)
	if err != nil {
		return nil, err
	}

	if err := validateOptions.StructExcept(options, "TracingService", "BusinessServices", "AuthenticationService", "AuthenticationEnabled"); err != nil {
		return nil, errors.Wrap(err, "invalid internal server options")
	}

	return &InternalServer{serverOptions: options}, nil
}

func applyOptions(opts []Option) (*serverOptions, error) {
	options := &serverOptions{}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("server option must not be nil")
		}

		opt(options)
	}

	return options, nil
}
