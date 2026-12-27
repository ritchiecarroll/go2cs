// PromotedMethodNamedLikeStruct guards a struct that implements an interface whose method is named like the struct
// itself (go.opentelemetry.io/auto/sdk's span, tracer and tracerProvider, through embedded.Span's span() and its
// twins; atlas class #8): a member may not share its enclosing type's name (CS0542), so the promoted method is
// implemented explicitly.
package main

import (
	"fmt"

	"PromotedMethodNamedLikeStruct/embedded"
	"PromotedMethodNamedLikeStruct/sdk"
	"PromotedMethodNamedLikeStruct/trace"
)

func main() {
	var tp trace.TracerProvider = sdk.NewTracerProvider("svc.")
	t := tp.Tracer("api")
	s := t.Start("op")
	fmt.Println(s.Name())

	var any1 any = s
	_, isSpan := any1.(trace.Span)
	fmt.Println(isSpan)

	switch any(tp).(type) {
	case embedded.Tracer:
		fmt.Println("a tracer")
	case embedded.TracerProvider:
		fmt.Println("a provider")
	}
	_, isTracer := any(t).(embedded.Tracer)
	fmt.Println(isTracer, sdk.Checks())
	fmt.Println(sdk.Hidden())

	aliased()
}
