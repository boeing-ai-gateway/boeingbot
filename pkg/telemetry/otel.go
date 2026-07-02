package telemetry

import (
	"context"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Otel is a no-op OpenTelemetry placeholder.
// No traces are exported to any external service.
type Otel struct{}

func (o *Otel) Shutdown(_ context.Context) error {
	return nil
}

// New returns a no-op Otel instance. No external telemetry is configured or exported.
// The TracerProvider is set to NeverSample so spans are created in-process
// (for internal tracing/correlation) but never exported anywhere.
func New(_ context.Context) (*Otel, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
	otel.SetTracerProvider(tp)

	return &Otel{}, nil
}

// exportEnabled is kept for test compatibility but export is always disabled at runtime.
func exportEnabled() bool {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("OTEL_TRACES_EXPORTER")), "none") {
		return false
	}

	for _, k := range []string{
		"OTEL_TRACES_EXPORTER",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT",
	} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		return true
	}
	return false
}
