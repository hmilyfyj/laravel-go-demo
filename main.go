package main

import (
	laravel "go.laravel.com"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"app/bootstrap"
	"app/support/telemetry"
)

func main() {
	options := bootstrap.Options()
	options.TracerProvider = sdktrace.NewTracerProvider(
		sdktrace.WithSyncer(telemetry.Exporter),
	)

	laravel.Run(options)
}
