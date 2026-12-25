// Guards the GENERIC self-referential constraint-proxy conversion — the crypto/elliptic
// nistCurve[Point nistPoint[Point]] shape. A generic struct whose type parameter carries a
// SELF-REFERENTIAL generic method-set constraint (`curve[Point point[Point]]`) implements a
// non-generic interface (`Curve`) via POINTER receiver and is instantiated more than one way
// (`curve[*p224]`, `curve[*p384]`). Because the C# box `ж<p224>` cannot nominally implement
// `point<ж<p224>>`, the converter substitutes a generated proxy `p224жpoint : point<itself>`
// for the type argument (implicit ж↔proxy conversions marshal every T-boundary), the generic
// struct implements the interface through ONE generic adapter `curveжCurve<Point>`, and a
// `newPoint func() Point` field's method-group initializer is re-wrapped as a lambda so the proxy
// return converts. Also exercises a tuple-returning constraint method (`checked([]byte) (T, error)`).
package main

import "fmt"

// point is a self-referential generic constraint, mirroring crypto/elliptic's nistPoint[T].
type point[T any] interface {
	lock() string
	event(T) T
	checked([]byte) (T, error)
}

// p224 and p384 are two concrete point types (mirroring nistec.P224Point / P384Point); their
// methods are POINTER-receiver, so *p224 / *p384 satisfy point[*p224] / point[*p384].
type p224 struct{ v int }

func (p *p224) lock() string                    { return "p224" }
func (p *p224) event(o *p224) *p224             { return &p224{v: p.v + o.v} }
func (p *p224) checked(b []byte) (*p224, error) { return &p224{v: int(b[0])}, nil }

func newP224() *p224 { return &p224{v: 1} }

type p384 struct{ v int }

func (p *p384) lock() string                    { return "p384" }
func (p *p384) event(o *p384) *p384             { return &p384{v: p.v * o.v} }
func (p *p384) checked(b []byte) (*p384, error) { return &p384{v: int(b[0])}, nil }

func newP384() *p384 { return &p384{v: 2} }

// curve is a generic Curve implementation over a point, mirroring
// nistCurve[Point nistPoint[Point]]. It carries a newPoint FUNC field (mirroring nistCurve's
// newPoint func() Point) plus a base value of the constrained type parameter.
type curve[Point point[Point]] struct {
	name     string
	newPoint func() Point
	base     Point
}

// Curve is the non-generic interface curve implements via POINTER receiver.
type Curve interface {
	params() string
	sealed() string
	fixed() string
	stackalloc() string
}

func (c *curve[Point]) params() string { return c.name }

func (c *curve[Point]) sealed() string { return c.base.lock() }

// Combined uses the constraint method that consumes AND returns the type parameter.
func (c *curve[Point]) fixed() string {
	return c.base.event(c.base).lock()
}

// Fresh calls the newPoint func field and the tuple-returning constraint method.
func (c *curve[Point]) stackalloc() string {
	p := c.newPoint()
	r, _ := p.checked([]byte{7})
	return r.lock()
}

// describe and build are the GENERIC FUNCTION forms of the same constraint — the shape
// crypto/internal/nistec's testEquivalents[P nistPoint[P]] / benchmarkScalarMult[P nistPoint[P]]
// take. The proxy machinery was reachable only from a generic NAMED TYPE (curve[*p224] above), so
// these rendered the raw box `ж<p224>` against `where P : point<P>` — 16 CS0311 in nistec, which
// build-blocked its whole 2,200-verdict suite.
//
// describe's type argument is INFERRED by Go from an ordinary value argument, which is exactly why
// the emission must state it explicitly: C# infers the box from that same argument.
func describe[P point[P]](p P) string {
	return p.lock() + "/" + p.event(p).lock()
}

// build takes the constrained type behind a FUNC parameter, so the delegate position carries the
// proxy and a method-group argument cannot convert into it (CS0407) — it is re-wrapped as a lambda.
func build[P point[P]](newPoint func() P, tag string) string {
	p := newPoint()
	r, _ := p.checked([]byte{9})
	return tag + ":" + r.lock()
}

func main() {
	var c1 Curve = &curve[*p224]{name: "c224", newPoint: newP224, base: &p224{v: 3}}
	var c2 Curve = &curve[*p384]{name: "c384", newPoint: newP384, base: &p384{v: 5}}

	// Generic FUNCTION instantiation over the same self-referential constraint: the
	// inferred-from-a-value form and the method-group-factory form.
	fmt.Println(describe(&p224{v: 4}), describe(&p384{v: 6}))
	fmt.Println(build(newP224, "b224"), build(newP384, "b384"))

	fmt.Println(c1.params(), c1.sealed(), c1.fixed(), c1.stackalloc())
	fmt.Println(c2.params(), c2.sealed(), c2.fixed(), c2.stackalloc())

	for _, c := range []Curve{c1, c2} {
		fmt.Println(c.params(), "->", c.sealed(), "->", c.fixed(), "->", c.stackalloc())
	}
}
