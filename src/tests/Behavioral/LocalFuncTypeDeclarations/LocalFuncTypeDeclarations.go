// Func types declared inside a function, and func types whose unnamed parameter is a struct or interface literal.
//
// A local type is lifted to a member of the package class. Every other kind is lifted internal; a func type took the
// access of its lifted name, `Run_next`, which starts with its function's, so inside an exported function it was public
// over a local or unexported type: CS0058 for a result, CS0059 for a parameter. A local func type that mentions
// itself, `type loop func(int) loop`, wrote its own Go name, which nothing declares (CS0246). And an unnamed parameter's
// struct literal reached the signature as Go source.
package main

import (
	"fmt"
	"reflect"
)

type hidden struct{ n int }

type Shown struct{ N int }

func Run() string {
	type item struct{ v int }
	type items []item
	type next func() item
	type visit func(item, hidden) bool
	type chain func(next) visit
	type holder struct {
		Next  next
		Visit visit
	}
	type source interface {
		Make() next
	}
	type table map[string]visit
	type loop func(int) loop

	calls := 0
	n := next(func() item { calls++; return item{calls} })
	var c chain = func(n next) visit { return func(i item, h hidden) bool { return n().v > i.v+h.n } }
	h := holder{Next: n, Visit: c(n)}
	t := table{"a": h.Visit}
	var l loop
	total := 0
	l = func(k int) loop { total += k; return l }
	l(1)(2)(3)
	_, isSource := any(h).(source)
	out := fmt.Sprintf("%T %T %T %T %T %v", n, c, h, t, l, isSource)
	return fmt.Sprint(out, " ", h.Visit(item{0}, hidden{1}), t["a"](item{5}, hidden{0}), len(items{n(), n()}), total)
}

type Exported struct{}

func (Exported) Each() any {
	type Pair struct{ A, B int }
	type Walk func(Pair) (hidden, *Pair)
	return Walk(func(p Pair) (hidden, *Pair) { return hidden{p.A + p.B}, &p })
}

func unexported() any {
	type Out struct{ N int }
	type fn func(...Out) []Out
	return fn(func(o ...Out) []Out { return o })
}

func Generic[T any](v T) string {
	type box struct{ v T }
	type get func() box
	g := get(func() box { return box{v} })
	return fmt.Sprintf("%v", g().v)
}

func surveyed() {
	fmt.Println(Run())
	fmt.Println(reflect.TypeOf(Exported{}.Each()), reflect.TypeOf(unexported()))
	fmt.Println(Generic(4), Generic(Shown{5}))
}

var Table = map[string]func() any{
	"a": func() any {
		type key struct{ k int }
		type Fn func(key) key
		return Fn(func(k key) key { return key{k.k + 1} })
	},
}

var Direct = func() any {
	type rec func(int) rec
	var r rec
	n := 0
	r = func(k int) rec { n += k; return r }
	r(1)(2)
	return fmt.Sprintf("%T %d", r, n)
}()

func Alias() any {
	type item struct{ v int }
	type Mk = func() item
	type Over Mk
	type Again Over
	type pair func(a Over, b *Again) (Mk, error)
	var m Mk = func() item { return item{3} }
	return fmt.Sprintf("%T %T %T %v", Over(m), Again(m), pair(nil), Over(m)().v)
}

func Tree() any {
	type anon func(struct{ X int }) struct{ Y hidden }
	type walk func(int, walk) walk
	type both func(func(both) both) map[string]both
	f := anon(func(s struct{ X int }) struct{ Y hidden } { return struct{ Y hidden }{hidden{s.X}} })
	var w walk
	w = func(n int, next walk) walk {
		if n == 0 {
			return nil
		}
		return next
	}
	return fmt.Sprintf("%T %T %T %v %v", f, w, both(nil), f(struct{ X int }{4}), w(1, w)(0, w) == nil)
}

func List[T any](vs ...T) int {
	type step func(int) step
	type node func() (T, node)
	var build func(i int) node
	build = func(i int) node {
		if i == len(vs) {
			return nil
		}
		return func() (T, node) { return vs[i], build(i + 1) }
	}
	n := 0
	for at := build(0); at != nil; n++ {
		_, at = at()
	}
	var s step
	s = func(k int) step { n += k; return s }
	s(10)(20)
	return n
}

type Runner struct{}

func (Runner) Do() string {
	type cb func(Runner) cb
	var c cb
	c = func(Runner) cb { return c }
	return fmt.Sprintf("%T", c(Runner{})(Runner{}))
}

type Measure func(struct{ X int }, interface{ Len() int }) int

// Weigh is a second func type with an unnamed struct parameter, of another shape.
type Weigh func(struct{ G float64 }) float64

type size int

func (s size) Len() int { return int(s) }

func apply(f func(struct{ X, Y int }, string) int) int { return f(struct{ X, Y int }{5, 6}, "") }

func main() {
	surveyed()
	fmt.Println(Measure(func(s struct{ X int }, l interface{ Len() int }) int { return s.X * l.Len() })(struct{ X int }{4}, size(3)))
	fmt.Println(Weigh(func(s struct{ G float64 }) float64 { return s.G / 2 })(struct{ G float64 }{5}))
	fmt.Println(apply(func(s struct{ X, Y int }, _ string) int { return s.X * s.Y }))
	fmt.Printf("%T\n", Table["a"]())
	fmt.Println(Direct)
	fmt.Println(Alias())
	fmt.Println(Tree())
	fmt.Println(List("a", "b", "c"), List[int]())
	fmt.Println(Runner{}.Do())
}
