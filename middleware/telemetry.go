package middleware

import (
	"go.laravel.com/web"
	"go.opentelemetry.io/otel/trace"

	"app/support/telemetry"
)

type Telemetry struct{}

func (Telemetry) Handle(r *web.Request, next web.Next) *web.Response {
	telemetry.TrackStart()
	defer telemetry.TrackEnd()

	res := next(r)
	if sc := trace.SpanFromContext(r).SpanContext(); sc.HasTraceID() {
		res = res.WithHeader("X-Trace-Id", sc.TraceID().String())
	}

	return res
}
