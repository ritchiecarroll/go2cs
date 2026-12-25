// PromotedMethodNamedLikeStruct guards a struct that implements an interface whose method is named like the struct
// itself (go.opentelemetry.io/auto/sdk's span, tracer and tracerProvider, through embedded.Span's span() and its
// twins; atlas class #8): a member may not share its enclosing type's name (CS0542), so the promoted method is
// implemented explicitly.
package main

import (
	"fmt"
	"reflect"

	"example.com/otelw/embedded"
	"example.com/otelw/noop"
	"example.com/otelw/sdk"
	"example.com/otelw/trace"
)

func main() {
	var tp trace.TracerProvider = sdk.NewTracerProvider("svc.")
	t := tp.Tracer("api")
	s := t.Start("op")
	fmt.Println(s.Name())

	var any1 any = s
	_, isSpan := any1.(trace.Span)
	fmt.Println(isSpan)

	_, a := any1.(embedded.Span)
	_, b := any(t).(embedded.Tracer)
	_, c := any(tp).(embedded.TracerProvider)
	_, d := any(t).(embedded.Span)
	fmt.Println(a, b, c, d)
	switch any(tp).(type) {
	case embedded.Tracer:
		fmt.Println("tracer")
	case embedded.TracerProvider:
		fmt.Println("provider")
	}
	var e embedded.Span = s
	fmt.Println(e != nil)
	_, f := any(e).(trace.Span)
	fmt.Println(f)
	n := noop.Tracer{}
	_, g := any(n).(embedded.Tracer)
	_, h := any(&n).(embedded.Tracer)
	fmt.Println(g, h)
	et := reflect.TypeFor[embedded.Span]()
	fmt.Println(reflect.TypeOf(s).Implements(et), reflect.TypeOf(s).Elem().Implements(et), reflect.TypeOf(t).Implements(et), reflect.TypeOf(n).Implements(reflect.TypeFor[embedded.Tracer]()))
	fmt.Println(sdk.Checks())
	fmt.Println(sdk.Wrapped())
}
