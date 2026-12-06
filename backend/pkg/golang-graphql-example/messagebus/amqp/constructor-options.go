package amqpbusmessage

import (
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	amqpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/signalhandler"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
)

// Option configures an AMQP service.
type Option func(*amqpService)

// WithConfigProvider supplies the current AMQP settings when opening or reopening connections and channels.
func WithConfigProvider(provider func() *amqpconfigmodels.AMQPConfig) Option {
	return func(svc *amqpService) {
		svc.ConfigProvider = provider
	}
}

// WithLogger supplies the logger used by the AMQP service.
func WithLogger(logger log.Logger) Option {
	return func(svc *amqpService) {
		svc.Logger = logger
	}
}

// WithTracingService supplies tracing for message publishing.
func WithTracingService(service tracing.Service) Option {
	return func(svc *amqpService) {
		svc.TracingService = service
	}
}

// WithSignalHandlerService supplies shutdown and active request tracking.
func WithSignalHandlerService(service signalhandler.Service) Option {
	return func(svc *amqpService) {
		svc.SignalHandlerService = service
	}
}

// WithMetricsService supplies message metrics.
func WithMetricsService(service metrics.Service) Option {
	return func(svc *amqpService) {
		svc.MetricsService = service
	}
}
