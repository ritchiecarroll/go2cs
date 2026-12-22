// NestedAnonStructLift guards the lift of an anonymous struct written inside a FUNC TYPE in a
// declared position, and inside the written type arguments of a generic function instantiation that
// is not called.
//
// Declared-type lifting walks composition (pointer, slice, array, map, chan) and instantiation, and
// a func declaration or func literal lifts its own parameter and result structs, but a struct one
// func type further down was never lifted: the declaration rendered the raw Go `struct{...}` text
// and the converter refused the run by name ("unresolved dynamic type"). Every shape below was
// refused that way. Each value is passed through the declared type so the output compares.
//
// The controls (a func literal's own struct parameter, a composite type argument) lifted before and
// must keep their names.
package main

import "fmt"

type holder struct {
	f func(struct{ A int }) int
}

type alias = func(struct{ B int }) int

var global func(struct{ C int }) int

func takes(cb func(struct{ E int }) int) int {
	return cb(struct{ E int }{5})
}

func ret() func() struct{ F int } {
	return func() struct{ F int } { return struct{ F int }{6} }
}

func one[T any](t T) T { return t }

func two[A, B any](a A, b B) string { return fmt.Sprintf("%v %v", a, b) }

type pair[A, B any] struct {
	a A
	b B
}

func main() {
	// a1: a struct field of func type
	h := holder{f: func(s struct{ A int }) int { return s.A * 2 }}
	fmt.Println("a1 field:", h.f(struct{ A int }{1}))

	// a2: an alias of a func type
	var a alias = func(s struct{ B int }) int { return s.B + 10 }
	fmt.Println("a2 alias:", a(struct{ B int }{2}))

	// a3: a global var of func type
	global = func(s struct{ C int }) int { return s.C * s.C }
	fmt.Println("a3 global:", global(struct{ C int }{3}))

	// a4: a local var of func type, two names in one spec
	var lf, lg func(struct{ D int }) int
	lf = func(s struct{ D int }) int { return s.D }
	lg = lf
	fmt.Println("a4 local:", lf(struct{ D int }{4}), lg(struct{ D int }{40}))

	// a5: a func type nested in a declared parameter
	fmt.Println("a5 param:", takes(func(s struct{ E int }) int { return s.E + 100 }))

	// a6: a func type nested in a declared result
	fmt.Println("a6 result:", ret()().F)

	// a7: composed operands under a func type, and a func type under a chan
	var lc func(*struct{ G int }, map[string]struct{ H int }) int
	lc = func(p *struct{ G int }, m map[string]struct{ H int }) int { return p.G + m["k"].H }
	fmt.Println("a7 composed:", lc(&struct{ G int }{7}, map[string]struct{ H int }{"k": {70}}))
	ch := make(chan func(struct{ I int }) int, 1)
	ch <- func(s struct{ I int }) int { return s.I }
	fmt.Println("a7 chan:", (<-ch)(struct{ I int }{8}))

	// b1: an uncalled instantiation with a struct in a written type argument
	fv := two[int, []*struct{ B string }]
	fmt.Println("b1 value:", fv(1, nil))

	// b2: the same, a map of an anonymous struct, through a declared func var
	var lv func(map[int]struct{ J int }) map[int]struct{ J int } = one[map[int]struct{ J int }]
	fmt.Println("b2 declared:", lv(map[int]struct{ J int }{9: {90}})[9].J)

	// controls: a func literal's own struct parameter, and a composite type argument
	lit := func(s struct{ Z int }) int { return s.Z }
	fmt.Println("c1 literal:", lit(struct{ Z int }{11}))
	var p pair[int, []*struct{ E string }]
	fmt.Println("c2 composite:", p.a, len(p.b))
}
