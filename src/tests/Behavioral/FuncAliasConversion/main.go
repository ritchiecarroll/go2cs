// A value of a defined func type converted to an alias of an unnamed one, `lib.Handler(h)` with `type Handler = func(string) string`.
// The two are two C# delegate types, so the conversion copies the delegate, and a nil func stays nil.
package main

import (
	"fmt"
	"strings"

	"FuncAliasConversion/lib"
)

type MyH func(string) string
type Own = func(string) string
type MyA lib.Handler
type MyP lib.Pair
type G[T any] = func(T) T
type MyG func(int) int

func main() {
	h := MyH(strings.ToUpper)
	fmt.Println(lib.Handler(h)("a"), (func(string) string)(h)("b"), Own(h)("c"), lib.Use(h))
	a := MyA(strings.ToUpper)
	x := lib.Handler(a)
	fmt.Println(x("d"), Own(a)("e"), lib.Named(a)("f"), MyH(a)("g"))
	var i any = lib.Handler(h)
	_, isFunc := i.(func(string) string)
	_, isMyH := i.(MyH)
	fmt.Printf("%T %v %v\n", i, isFunc, isMyH)
	p := MyP(func(n int, s ...string) (int, error) { return n + len(s), nil })
	n, err := lib.Pair(p)(1, "x", "y")
	fmt.Println(n, err)
	fmt.Println(G[int](MyG(func(i int) int { return i + 1 }))(4))
	var np MyH
	fmt.Println(lib.Handler(np) == nil, Own(np) == nil)
	f := lib.Handler(h)
	h = nil
	fmt.Println(f("k"))
	others()
}

type Again = lib.Handler
type AN = lib.Named

func (h MyH) Twice(s string) string { return h(h(s)) }

var global = lib.Handler(MyH(strings.ToTitle))

type visitor func(n node) visitor
type node struct{ next []node }
type Walk = func(node) visitor

func inGeneric[T any](f MyG2[T], v T) T {
	type local = func(T) T
	return local(f)(v)
}

type MyG2[T any] func(T) T

func fromParam[F ~func(string) string](f F) string { return lib.Handler(f)("p") }

func others() {
	h := MyH(strings.ToUpper)
	fmt.Println(Again(h)("a"), AN(h)("b"), global("g"), Again(h.Twice)("t"), lib.Handler(func(s string) string { return s + "!" })("lit"))
	type loc = func(string) string
	fmt.Println(loc(h)("l"), inGeneric(func(i int) int { return i * 2 }, 21), fromParam(h), fromParam(strings.ToUpper))
	func() {
		defer lib.Handler(h)("deferred")
		lib.Handler(h)("statement")
	}()
	hs := []lib.Handler{lib.Handler(h), h, strings.ToLower}
	m := map[string]lib.Handler{"k": lib.Handler(h)}
	fmt.Println(hs[0]("X"), hs[1]("y"), hs[2]("Z"), m["k"]("m"))
	calls := 0
	next := func() MyH { calls++; return h }
	fmt.Println(lib.Handler(next())("n"), calls)
	count := 0
	v := visitor(func(n node) visitor { count += len(n.next); return nil })
	fmt.Println(Walk(v)(node{make([]node, 3)}) == nil, count)
	defer func() { fmt.Println("recovered", recover() != nil) }()
	var nilH MyH
	lib.Handler(nilH)("x")
}
