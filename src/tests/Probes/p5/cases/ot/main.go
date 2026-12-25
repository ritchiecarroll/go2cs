package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	ctx := context.Background()
	rec := tracetest.NewInMemoryExporter()
	var buf bytes.Buffer
	out, err := stdouttrace.New(stdouttrace.WithWriter(&buf), stdouttrace.WithoutTimestamps())
	fmt.Println("exporter", err)
	res := resource.NewSchemaless(attribute.String("service.name", "demo"), attribute.Int("n", 3))
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(rec), sdktrace.WithSyncer(out), sdktrace.WithResource(res), sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(1))))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	tr := otel.Tracer("demo", trace.WithInstrumentationVersion("1.2"))
	pctx, parent := tr.Start(ctx, "parent", trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(attribute.StringSlice("ss", []string{"a", "b"}), attribute.Float64("f", 1.5)))
	cctx, child := tr.Start(pctx, "child")
	child.AddEvent("ev", trace.WithAttributes(attribute.Bool("ok", true)))
	child.RecordError(errors.New("boom"))
	child.SetStatus(codes.Error, "bad")
	m, err := baggage.NewMember("k", "v1")
	fmt.Println(m, err)
	bg, err := baggage.New(m)
	fmt.Println(bg, err)
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(baggage.ContextWithBaggage(cctx, bg), carrier)
	fmt.Println(carrier["baggage"], len(carrier["traceparent"]), strings.HasSuffix(carrier["traceparent"], "-01"))
	ex := otel.GetTextMapPropagator().Extract(ctx, carrier)
	sc := trace.SpanContextFromContext(ex)
	fmt.Println(sc.IsRemote(), sc.IsSampled(), sc.TraceID() == child.SpanContext().TraceID(), baggage.FromContext(ex).Member("k").Value())
	child.End()
	parent.End()
	for _, s := range rec.GetSpans() {
		fmt.Println(s.Name, s.SpanKind, s.Status.Code, s.Status.Description, s.Attributes, len(s.Events), s.Parent.IsValid(), s.InstrumentationScope.Name, s.InstrumentationScope.Version, s.Resource)
		for _, e := range s.Events {
			fmt.Println("  ", e.Name, e.Attributes)
		}
	}
	fmt.Println(strings.Count(buf.String(), `"Name":"`), strings.Contains(buf.String(), `"Description":"bad"`))

	rd := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(rd), sdkmetric.WithResource(res))
	otel.SetMeterProvider(mp)
	mt := otel.Meter("m")
	c, err := mt.Int64Counter("hits", metric.WithDescription("d"), metric.WithUnit("1"))
	fmt.Println(err)
	h, err := mt.Float64Histogram("lat", metric.WithExplicitBucketBoundaries(1, 5, 10))
	fmt.Println(err)
	_, err = mt.Int64ObservableGauge("g", metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error { o.Observe(42); return nil }))
	fmt.Println(err)
	c.Add(ctx, 2, metric.WithAttributes(attribute.String("r", "x")))
	c.Add(ctx, 3, metric.WithAttributes(attribute.String("r", "x")))
	h.Record(ctx, 0.5)
	h.Record(ctx, 7)
	var rm metricdata.ResourceMetrics
	fmt.Println(rd.Collect(ctx, &rm))
	for _, sm := range rm.ScopeMetrics {
		for _, md := range sm.Metrics {
			switch d := md.Data.(type) {
			case metricdata.Sum[int64]:
				for _, p := range d.DataPoints {
					fmt.Println(md.Name, md.Description, md.Unit, d.IsMonotonic, d.Temporality, p.Value, p.Attributes.Encoded(attribute.DefaultEncoder()))
				}
			case metricdata.Histogram[float64]:
				for _, p := range d.DataPoints {
					fmt.Println(md.Name, p.Count, p.Sum, p.Bounds, p.BucketCounts, p.Min, p.Max)
				}
			case metricdata.Gauge[int64]:
				for _, p := range d.DataPoints {
					fmt.Println(md.Name, p.Value)
				}
			}
		}
	}
	fmt.Println(tp.Shutdown(ctx), mp.Shutdown(ctx))
}
