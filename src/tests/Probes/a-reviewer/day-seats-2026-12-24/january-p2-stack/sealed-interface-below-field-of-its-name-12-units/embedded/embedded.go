// Package embedded holds the marker interfaces, as OpenTelemetry's trace/embedded does.
package embedded

type Span interface{ span() }

type Tracer interface{ tracer() }
