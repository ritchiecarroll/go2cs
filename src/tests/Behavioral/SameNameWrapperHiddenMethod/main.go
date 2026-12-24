// A struct over a wrapper of one's own that is named like the interface it embeds: Go promotes the interface's methods
// through the wrapper, those that the other package keeps to itself too, so an assertion to the interface finds them. No
// value here is converted to such an interface: the assertions are the only use.
package main

import (
	"fmt"
	"reflect"

	"SameNameWrapperHiddenMethod/embedded"
	"SameNameWrapperHiddenMethod/noop"
	"SameNameWrapperHiddenMethod/trace"
	"SameNameWrapperHiddenMethod/wrap"
)

type Span struct{ trace.Span }

type Outer struct{ Span }
type OuterPointer struct{ *Span }
type Third struct{ Outer }
type ThirdPointer struct{ *Outer }

type Mark struct{ trace.Mark }
type OuterMark struct{ Mark }
type OuterMarkPointer struct{ *Mark }

// wrap's structs are another package's.
type Foreign struct{ wrap.Span }
type ForeignPointer struct{ *wrap.Span }
type ForeignDeep struct{ wrap.Deep }
type ForeignPointerDeep struct{ wrap.PointerDeep }
type ForeignDefined struct{ wrap.Defined }

// noop's struct has the interface's other methods itself, as go.opentelemetry.io/otel/trace/noop's Span does.
type NoopSpan struct {
	noop.Span
	N int
}
type NoopPointer struct{ *noop.Span }
type OuterNoop struct{ NoopSpan }
type OuterNoopPointer struct{ NoopPointer }

// A field of the struct has the name.
type mid struct{ trace.Span }
type FieldHides struct {
	mid
	Span int
}

// A method of one's own beside the promoted ones.
type Own struct{ Span }

func (Own) Name() string { return "own" }

type OwnPointer struct{ Span }

func (*OwnPointer) Name() string { return "own pointer" }

type OwnDirect struct{ trace.Span }

func (OwnDirect) Name() string { return "own direct" }

type OverOwnDirect struct {
	OwnDirect
	Span int
}

type OwnDirectPointer struct{ trace.Span }

func (*OwnDirectPointer) Name() string { return "own direct pointer" }

type OverOwnDirectPointer struct {
	*OwnDirectPointer
	Span int
}

// Partial's Name is another method than the interface's, and OverPartial has the right one again.
type Partial struct{ trace.Span }

func (Partial) Name() int { return 1 }

type OverPartial struct {
	Partial
	Span int
}

func (OverPartial) Name() string { return "over partial" }

type box[T any] struct {
	trace.Span
	value T
}
type OverBox struct {
	box[int]
	Span string
}

type defined mid
type OverDefined struct {
	defined
	Span int
}

// Rival has a method span of its own package.
type Rival struct{ Span }

func (Rival) span() string { return "rival" }

// Two of them, equally deep, give none.
type sibling struct{ trace.Span }
type Tied struct {
	Span
	sibling
}

func show(name string, value any) {
	s, ok := value.(trace.Span)
	text := "no"

	if ok {
		text = s.Name()
	}

	fmt.Printf("%s: %t %s | %s | %s\n", name, ok, text, embedded.Read(value), trace.ReadMark(value))
}

func main() {
	t := trace.New("t")
	s := Span{t}
	w := wrap.Span{Span: t}
	m := Mark{trace.NewMark("m")}
	n := &noop.Span{Span: embedded.New("sealed noop")}

	show("Span", s)
	show("*Span", &s)
	show("Outer", Outer{s})
	show("*Outer", &Outer{s})
	show("OuterPointer", OuterPointer{&s})
	show("*OuterPointer", &OuterPointer{&s})
	show("Third", Third{Outer{s}})
	show("*Third", &Third{Outer{s}})
	show("ThirdPointer", ThirdPointer{&Outer{s}})
	show("*ThirdPointer", &ThirdPointer{&Outer{s}})

	show("Mark", m)
	show("OuterMark", OuterMark{m})
	show("*OuterMark", &OuterMark{m})
	show("OuterMarkPointer", OuterMarkPointer{&m})
	show("*OuterMarkPointer", &OuterMarkPointer{&m})

	show("Foreign", Foreign{w})
	show("*Foreign", &Foreign{w})
	show("ForeignPointer", ForeignPointer{&w})
	show("*ForeignPointer", &ForeignPointer{&w})
	show("ForeignDeep", ForeignDeep{wrap.Deep{Span: w}})
	show("*ForeignDeep", &ForeignDeep{wrap.Deep{Span: w}})
	show("ForeignPointerDeep", ForeignPointerDeep{wrap.PointerDeep{Span: &w}})
	show("*ForeignPointerDeep", &ForeignPointerDeep{wrap.PointerDeep{Span: &w}})
	show("ForeignDefined", ForeignDefined{wrap.Defined{Span: w}})
	show("*ForeignDefined", &ForeignDefined{wrap.Defined{Span: w}})

	show("NoopSpan", NoopSpan{*n, 1})
	show("*NoopSpan", &NoopSpan{*n, 1})
	show("NoopPointer", NoopPointer{n})
	show("*NoopPointer", &NoopPointer{n})
	show("OuterNoop", OuterNoop{NoopSpan{*n, 1}})
	show("*OuterNoop", &OuterNoop{NoopSpan{*n, 1}})
	show("OuterNoopPointer", OuterNoopPointer{NoopPointer{n}})
	show("*OuterNoopPointer", &OuterNoopPointer{NoopPointer{n}})

	show("FieldHides", FieldHides{mid{t}, 1})
	show("*FieldHides", &FieldHides{mid{t}, 1})
	show("Own", Own{s})
	show("*Own", &Own{s})
	show("OwnPointer", OwnPointer{s})
	show("*OwnPointer", &OwnPointer{s})
	show("OwnDirect", OwnDirect{t})
	show("OverOwnDirect", OverOwnDirect{OwnDirect{t}, 1})
	show("*OverOwnDirect", &OverOwnDirect{OwnDirect{t}, 1})
	show("OwnDirectPointer", OwnDirectPointer{t})
	show("*OwnDirectPointer", &OwnDirectPointer{t})
	show("OverOwnDirectPointer", OverOwnDirectPointer{&OwnDirectPointer{t}, 1})
	show("*OverOwnDirectPointer", &OverOwnDirectPointer{&OwnDirectPointer{t}, 1})
	show("Partial", Partial{t})
	show("*Partial", &Partial{t})
	show("OverPartial", OverPartial{Partial{t}, 1})
	show("*OverPartial", &OverPartial{Partial{t}, 1})
	show("OverBox", OverBox{box[int]{t, 1}, ""})
	show("*OverBox", &OverBox{box[int]{t, 1}, ""})
	show("defined", defined{t})
	show("*defined", &defined{t})
	show("OverDefined", OverDefined{defined{t}, 1})
	show("*OverDefined", &OverDefined{defined{t}, 1})
	show("Tied", Tied{s, sibling{t}})
	show("*Tied", &Tied{s, sibling{t}})

	fmt.Println(Rival{s}.span(), Outer{s}.Span.Name(), Outer{s}.Name())

	span := reflect.TypeOf((*trace.Span)(nil)).Elem()

	for _, v := range []any{Outer{s}, &Outer{s}, OuterPointer{&s}, ForeignDeep{wrap.Deep{Span: w}}, NoopPointer{n}, Partial{t}, &OwnDirectPointer{t}, defined{t}, Tied{s, sibling{t}}} {
		vt := reflect.TypeOf(v)
		fmt.Println(vt, vt.Implements(span), vt.NumMethod())
	}

	names()
}
