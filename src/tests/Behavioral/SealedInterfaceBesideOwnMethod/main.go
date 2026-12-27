package main

import (
	"fmt"
	"reflect"

	"SealedInterfaceBesideOwnMethod/ask"
	"SealedInterfaceBesideOwnMethod/emb"
	"SealedInterfaceBesideOwnMethod/trace"
)

// Wrap has the span of emb. Each struct over it has that one and a span of this package, which Go tells apart.
type Wrap struct{ trace.Span }

type Over struct{ Wrap }

func (Over) span() int  { return 1 }
func (Over) Count() int { return 7 }

type OverPointer struct{ Wrap }

func (*OverPointer) span() int  { return 2 }
func (*OverPointer) Count() int { return 8 }

// Same has a span with the signature of emb's.
type Same struct{ Wrap }

func (Same) span() string { return "main's" }

type Field struct {
	Wrap
	span int
}

type Direct struct{ trace.Span }

func (Direct) span() string { return "main's" }

// Span is named like the interface.
type Span struct{ trace.Span }

type OverSpan struct{ Span }

func (OverSpan) span() {}

type OverSpanPointer struct{ Span }

func (*OverSpanPointer) span() {}

type own struct{}

func (own) span() string { return "main's" }

type Two struct {
	Wrap
	own
}

// Has gets emb's span from a struct, and the rest of trace.Span is its own.
type Has struct{ emb.Base }

func (Has) Name() string { return "has" }
func (Has) End()         {}
func (*Has) Count() int  { return 9 }

type Generic[T any] struct {
	Wrap
	value T
}

func (Generic[T]) span() T { var zero T; return zero }

func is(name string, v any) {
	s, ok := v.(trace.Span)
	fmt.Print(name, ": ", ok)

	if ok {
		fmt.Print(" ", s.Name(), " ", emb.Call(s))
	}

	fmt.Print(", ", emb.CallAny(v))

	count, isCounter := ask.Count(v)
	fmt.Print(", ", count, " ", isCounter, " ", ask.IsOther(v), " ", ask.CallCounter(v))
	fmt.Print(", ", reflect.TypeOf(v).Implements(reflect.TypeFor[trace.Span]()))

	switch t := v.(type) {
	case trace.Span:
		fmt.Println(", case", t.Name())
	default:
		fmt.Println(", default")
	}
}

func main() {
	w := Wrap{trace.New("in")}
	is("Wrap", w)
	is("*Wrap", &w)
	is("Over", Over{w})
	is("*Over", &Over{w})
	is("OverPointer", OverPointer{w})
	is("*OverPointer", &OverPointer{w})
	is("Same", Same{w})
	is("*Same", &Same{w})
	is("Field", Field{Wrap: w})
	is("*Field", &Field{Wrap: w})
	is("Direct", Direct{w.Span})
	is("*Direct", &Direct{w.Span})
	is("OverSpan", OverSpan{Span{w.Span}})
	is("*OverSpan", &OverSpan{Span{w.Span}})
	is("OverSpanPointer", OverSpanPointer{Span{w.Span}})
	is("*OverSpanPointer", &OverSpanPointer{Span{w.Span}})
	is("Two", Two{Wrap: w})
	is("*Two", &Two{Wrap: w})
	is("Has", Has{})
	is("*Has", &Has{})
	is("Generic[int]", Generic[int]{Wrap: w})
	is("*Generic[int]", &Generic[int]{Wrap: w})

	fmt.Println(Over{}.span(), (&OverPointer{}).span(), Same{}.span(), Direct{}.span(), Two{}.span(), Generic[string]{}.span() == "")
}
