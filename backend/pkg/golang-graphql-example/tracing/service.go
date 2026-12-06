package tracing

import (
	"context"
	"net/url"
	"time"

	"emperror.dev/errors"
	"github.com/ravilushqa/otelgqlgen"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"gorm.io/gorm"

	gqlgraphql "github.com/99designs/gqlgen/graphql"
	b3propagator "go.opentelemetry.io/contrib/propagators/b3"
	jaegerpropagator "go.opentelemetry.io/contrib/propagators/jaeger"
	otpropagator "go.opentelemetry.io/contrib/propagators/ot"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	oteltrace "go.opentelemetry.io/otel/trace"
	gormtracing "gorm.io/plugin/opentelemetry/tracing"

	tracingconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/version"
)

const (
	parentTraceIDTag = "parent-trace-id"
	childTraceIDTag  = "child-trace-id"
	serviceName      = "golang-graphql-example"
	tracerName       = serviceName
)

type service struct {
	tracerProvider *tracesdk.TracerProvider
	tracer         oteltrace.Tracer
	ConfigProvider func() *tracingconfigmodels.TracingConfig `validate:"required"`
}

func (*service) DatabaseMiddleware() gorm.Plugin {
	return gormtracing.NewPlugin(gormtracing.WithoutMetrics(), gormtracing.WithoutServerAddress())
}

func (*service) GraphqlMiddleware() gqlgraphql.HandlerExtension {
	return otelgqlgen.Middleware()
}

func (s *service) GetTracer() oteltrace.Tracer {
	return s.tracer
}

func (s *service) StartTrace(
	ctx context.Context,
	operationName string,
	opts ...oteltrace.SpanStartOption,
) (context.Context, Trace) {
	// Start a new span from tracer
	ctx, sp := s.tracer.Start(ctx, operationName, opts...)

	// Return trace object with span
	return ctx, &trace{span: sp}
}

func (s *service) StartUncorrelatedChildTrace(
	ctx context.Context,
	parentTrace Trace,
	childTraceName, uncorrelatedTraceName string,
) *UncorrelatedTraceOutput {
	cCtx, cTrace := parentTrace.GetChildTrace(ctx, childTraceName)

	// Create a new trace from scratch to avoid having to much traces under the same parent
	uCtx, uTrace := s.StartTrace(ctx, uncorrelatedTraceName, oteltrace.WithNewRoot())

	// Reference parent trace and reverse
	cTrace.SetTag(childTraceIDTag, uTrace.GetTraceID())
	uTrace.SetTag(parentTraceIDTag, cTrace.GetTraceID())

	return &UncorrelatedTraceOutput{
		ChildTrace:          cTrace,
		ChildContext:        cCtx,
		UncorrelatedTrace:   uTrace,
		UncorrelatedContext: uCtx,
	}
}

func (s *service) Close() error {
	// Check if tracer provider exists
	if s.tracerProvider != nil {
		// Shutdown
		return errors.WithStack(s.tracerProvider.Shutdown(context.Background()))
	}

	// Default
	return nil
}

func (s *service) InitializeAndReload() error {
	cfg := s.ConfigProvider()
	if cfg == nil {
		cfg = &tracingconfigmodels.TracingConfig{}
	}

	// Build option array
	tracerOpts := []tracesdk.TracerProviderOption{}

	// Check if enabled
	if cfg.Enabled {
		// Init exporter
		var exp tracesdk.SpanExporter
		// Switch on type
		switch cfg.Type {
		case tracingconfigmodels.TracingOtelHTTPType:
			if cfg.OtelHTTP == nil {
				return errors.New("OTLP HTTP tracing configuration is missing")
			}

			ur, err := url.Parse(cfg.OtelHTTP.ServerURL)
			// Check error
			if err != nil {
				return errors.WithStack(err)
			}

			// Create options array
			opts := []otlptracehttp.Option{
				otlptracehttp.WithEndpoint(ur.Host),
				otlptracehttp.WithURLPath(ur.RawPath),
			}
			// Check if http is asked
			if ur.Scheme == "http" {
				opts = append(opts, otlptracehttp.WithInsecure())
			}
			// Check if timeout is set
			if cfg.OtelHTTP.TimeoutString != "" {
				dur, err2 := time.ParseDuration(cfg.OtelHTTP.TimeoutString)
				// Check error
				if err2 != nil {
					return errors.WithStack(err2)
				}
				// Save
				opts = append(opts, otlptracehttp.WithTimeout(dur))
			}
			// Check if headers are set
			if cfg.OtelHTTP.Headers != nil {
				opts = append(opts, otlptracehttp.WithHeaders(cfg.OtelHTTP.Headers))
			}

			// Create client
			client := otlptracehttp.NewClient(opts...)
			// Create exporter
			exporter, err := otlptrace.New(context.TODO(), client)
			// Check error
			if err != nil {
				return errors.WithStack(err)
			}
			// Save
			exp = exporter
		default:
			return errors.New("Tracing type not supported")
		}

		// Create batch params
		batchOpts := []tracesdk.BatchSpanProcessorOption{}
		// Check if max queue size is defined
		if cfg.MaxQueueSize != 0 {
			batchOpts = append(batchOpts, tracesdk.WithMaxQueueSize(cfg.MaxQueueSize))
		}
		// Check if max batch size is defined
		if cfg.MaxBatchSize != 0 {
			batchOpts = append(batchOpts, tracesdk.WithMaxExportBatchSize(cfg.MaxBatchSize))
		}

		// Exporter
		tracerOpts = append(tracerOpts, tracesdk.WithBatcher(exp, batchOpts...))
	}

	// Prepare attributes
	attributes := []attribute.KeyValue{
		semconv.ServiceName(serviceName),
		semconv.ServiceVersion(version.GetVersion().Version),
	}
	// Check if fixed tags exists
	if cfg.FixedTags != nil {
		for k, v := range cfg.FixedTags {
			attributes = append(attributes, *manageGenericAttribute(k, v))
		}
	}

	// Create resource with attributes
	res, err := resource.New(
		context.Background(),
		resource.WithFromEnv(),   // pull attributes from OTEL_RESOURCE_ATTRIBUTES and OTEL_SERVICE_NAME environment variables
		resource.WithProcess(),   // This option configures a set of Detectors that discover process information
		resource.WithOS(),        // This option configures a set of Detectors that discover OS information
		resource.WithContainer(), // This option configures a set of Detectors that discover container information
		resource.WithHost(),      // This option configures a set of Detectors that discover host information
		resource.WithAttributes(attributes...),
	)
	// Check error
	if err != nil {
		return errors.WithStack(err)
	}

	var sampler tracesdk.Sampler
	// Create sampling configuration
	switch cfg.SamplerType {
	// Check if there is always on sampler is defined or is not defined
	case "", tracingconfigmodels.TracingSamplerAlwaysOn:
		sampler = tracesdk.AlwaysSample()
	// Check if there is always off sampler is defined
	case tracingconfigmodels.TracingSamplerAlwaysOff:
		sampler = tracesdk.NeverSample()
	// Check if there is ratio sampler is defined
	case tracingconfigmodels.TracingSamplerRatio:
		// Check if there is a ratio configuration
		if cfg.SamplerCfg != nil && cfg.SamplerCfg.RatioCfg != nil {
			sampler = tracesdk.TraceIDRatioBased(cfg.SamplerCfg.RatioCfg.Ratio)
		}
	}

	// Add resources and sampling to options
	tracerOpts = append(tracerOpts,
		// Record information about this application in a Resource.
		tracesdk.WithResource(res),
		// Add sampler
		tracesdk.WithSampler(sampler),
	)

	// Create tracer provider
	tp := tracesdk.NewTracerProvider(
		tracerOpts...,
	)

	// Save tracer provider
	s.tracerProvider = tp

	// Save tracer provider
	otel.SetTracerProvider(tp)
	// Save propagator
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		// Jaeger propagator
		jaegerpropagator.Jaeger{},
		// B3 propagators
		b3propagator.New(b3propagator.WithInjectEncoding(b3propagator.B3SingleHeader)),
		b3propagator.New(b3propagator.WithInjectEncoding(b3propagator.B3MultipleHeader)),
		// OpenTracing propagator
		otpropagator.OT{},
		// Otel propagator
		propagation.Baggage{},
		propagation.TraceContext{},
	))

	// Create tracer
	tr := getTracerFromTraceProvider(tp)

	// Save it
	s.tracer = tr

	return nil
}

func getTracerFromTraceProvider(tp oteltrace.TracerProvider) oteltrace.Tracer {
	return tp.Tracer(tracerName)
}
