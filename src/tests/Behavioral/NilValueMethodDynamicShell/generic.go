package main

import (
	"fmt"
	"time"

	lib "go/nilvaluelib"
)

// A nil *T given to a type parameter: Go calls a value method that T declares through the (*T).M wrapper, whose panic
// names the method. One that T promotes faults on the nil pointer, and a pointer method takes it.

type list []int

func (l list) Name() string { return fmt.Sprint("list ", len(l)) }

type table map[string]int

func (t table) Name() string { return fmt.Sprint("table ", len(t)) }

type pair [2]int

func (p pair) Name() string { return fmt.Sprint("pair ", p[1]) }

type number int

func (n number) Name() string { return fmt.Sprint("number ", int(n)) }

type action func() string

func (a action) Name() string { return a() }

type generic[E any] struct{ e E }

func (g generic[E]) Name() string { return fmt.Sprint("generic ", g.e) }

type byPointer struct{ s string }

func (p *byPointer) Name() string {
	if p == nil {
		return "nil byPointer"
	}
	return p.s
}

type embedsPointer struct{ *inner }

type embedsNamer struct{ namer }

// overDerived has the method set of derived: Name is promoted.
type overDerived derived

// shadows declares the method that its embed has too.
type shadows struct{ inner }

func (s shadows) Name() string { return "own " + s.inner.Name() }

type ordered[T any] interface {
	Less(T) bool
	Name() string
}

type ord struct{ n int }

func (o ord) Less(p *ord) bool { return o.n < p.n }
func (o ord) Name() string     { return fmt.Sprint("ord ", o.n) }

type pointerTo[E any] interface {
	*E
	Name() string
}

func nameOf[T namer](v T) string                    { return v.Name() }
func bound[T namer](v T) string                     { f := v.Name; return f() }
func through[T namer](v T) string                   { return nameOf(v) }
func deferred[T namer](v T) string                  { defer v.Name(); return "body ran" }
func smaller[T ordered[T]](a, b T) string           { return fmt.Sprint(a.Less(b), " ", a.Name()) }
func eventOf[T eventer](v T) string                 { return v.event() }
func textOf[T fmt.Stringer](v T) string             { return v.String() }
func elementName[E any, P pointerTo[E]](p P) string { return p.Name() }
func joined[T namer](vs ...T) (s string) {
	for _, v := range vs {
		s += v.Name() + ";"
	}
	return s
}

type holder[T namer] struct{ v T }

func (h holder[T]) text() string { return h.v.Name() }

func genericCalls() {
	try("generic: struct", func() string { return nameOf((*inner)(nil)) })
	try("generic: slice", func() string { return nameOf((*list)(nil)) })
	try("generic: map", func() string { return nameOf((*table)(nil)) })
	try("generic: array", func() string { return nameOf((*pair)(nil)) })
	try("generic: number", func() string { return nameOf((*number)(nil)) })
	try("generic: func", func() string { return nameOf((*action)(nil)) })
	try("generic: generic struct", func() string { return nameOf((*generic[int])(nil)) })
	try("generic: pointer method", func() string { return nameOf((*byPointer)(nil)) })
	try("generic: promoted", func() string { return nameOf((*outer)(nil)) })
	try("generic: promoted through a pointer", func() string { return nameOf((*embedsPointer)(nil)) })
	try("generic: promoted through a nil pointer", func() string { return nameOf(&embedsPointer{}) })
	try("generic: promoted from an interface", func() string { return nameOf((*embedsNamer)(nil)) })
	try("generic: defined over an embed", func() string { return nameOf((*overDerived)(nil)) })
	try("generic: shadows its embed", func() string { return nameOf((*shadows)(nil)) })
	try("generic: method value", func() string { return bound((*inner)(nil)) })
	try("generic: through another", func() string { return through((*inner)(nil)) })
	try("generic: deferred", func() string { return deferred((*inner)(nil)) })
	try("generic: variadic", func() string { return joined(&inner{1}, nil) })
	try("generic: constraint over itself", func() string { return smaller((*ord)(nil), &ord{1}) })
	try("generic: pointer constraint", func() string { return elementName((*inner)(nil)) })
	try("generic: pointer constraint, pointer method", func() string { return elementName((*byPointer)(nil)) })
	try("generic: field", func() string { return holder[*inner]{}.text() })
	try("generic: keyword name", func() string { return eventOf((*K)(nil)) })
	try("generic: standard library's type", func() string { return textOf((*time.Time)(nil)) })
	try("generic: sibling package's type", func() string { return callGeneric((*lib.T)(nil)) })
	try("generic: sibling package's generic type", func() string { return callGeneric((*lib.FG[int])(nil)) })
	try("generic: sibling package's promoted", func() string { return callGeneric((*lib.D)(nil)) })
	try("generic: sibling package's pointer method", func() string { return callGeneric((*lib.P)(nil)) })
	try("generic: sibling package's function", func() string { return lib.ShowAny((*lib.T)(nil)) })
	try("generic: sibling package's function, own type", func() string { return lib.ShowAny((*mine)(nil)) })
	try("generic: not nil", func() string {
		return fmt.Sprint(nameOf(&inner{2}), " ", nameOf(&list{1}), " ", nameOf(&shadows{inner{3}}), " ", smaller(&ord{1}, &ord{2}), " ",
			elementName(&inner{4}), " ", holder[*inner]{&inner{5}}.text(), " ", eventOf(&K{6}), " ", callGeneric(lib.NewT(7)), " ", lib.ShowAny(&mine{}))
	})
}

type mine struct{}

func (mine) Show() string { return "mine" }

func callGeneric[S shower](s S) string { return s.Show() }
