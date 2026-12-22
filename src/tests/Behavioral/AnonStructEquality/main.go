package main

import (
	"fmt"
	"math"
	"sync"
)

// Each function below writes its own anonymous struct. Go has one type for every spelling of one.
func a() any { return struct{ X, Y int }{1, 2} }
func b() any { return struct{ X, Y int }{1, 2} }

func unexported() any { return struct{ x int }{1} }
func nested() any     { return struct{ In struct{ N int } }{struct{ N int }{3}} }
func nested2(n int) any {
	return struct{ In struct{ N int } }{struct{ N int }{n}}
}
func tagged() any {
	return struct {
		X int `k:"v"`
	}{1}
}
func untagged() any { return struct{ X int }{1} }
func blank(n int) any {
	return struct {
		A int
		_ int
	}{A: n}
}
func blank2(n int) any {
	return struct {
		A int
		_ int
	}{A: n}
}

func arr(n int) any  { return struct{ L [2]struct{ N int } }{[2]struct{ N int }{{1}, {n}}} }
func arr2(n int) any { return struct{ L [2]struct{ N int } }{[2]struct{ N int }{{1}, {n}}} }

func refs(p *int, c chan int, e error, v any) any {
	return struct {
		P *int
		C chan int
		E error
		V any
	}{p, c, e, v}
}
func refs2(p *int, c chan int, e error, v any) any {
	return struct {
		P *int
		C chan int
		E error
		V any
	}{p, c, e, v}
}

func inner() any  { return struct{ P *struct{ N int } }{} }
func inner2() any { return struct{ P *struct{ N int } }{} }

func float(f float64) any  { return struct{ F float64 }{f} }
func float2(f float64) any { return struct{ F float64 }{f} }

func fn() any { return struct{ F func() }{} }

func generic[T comparable](t T) any              { return struct{ A, B T }{t, t} }
func genericEqual[T comparable](x any, t T) bool { return struct{ A, B T }{t, t} == x }

type holder struct{ v any }

var cache sync.Map

func store(user, repo string, n int) { cache.Store(struct{ user, repo string }{user, repo}, n) }
func load(user, repo string) (any, bool) {
	return cache.Load(struct{ user, repo string }{user, repo})
}

func main() {
	fmt.Println(a() == b(), a() != b(), a() == any(struct{ X, Y int }{1, 2}), a() == any(struct{ X, Y int }{1, 3}))
	fmt.Println(unexported() == any(struct{ x int }{1}), nested() == nested2(3), nested() == nested2(4), tagged() == untagged())
	fmt.Println(blank(1) == blank2(1), blank(1) == blank2(2), arr(2) == arr2(2), arr(2) == arr2(3), inner() == inner2())

	n, c := 1, make(chan int)
	var nilp *int
	fmt.Println(refs(&n, c, nil, 1) == refs2(&n, c, nil, 1), refs(&n, c, nil, 1) == refs2(new(int), c, nil, 1),
		refs(nil, nil, nil, nil) == refs2(nil, nil, nil, nil), refs(nil, nil, nil, nil) == refs2(nil, nil, nil, nilp))
	fmt.Println(float(1) == float2(1), float(math.NaN()) == float2(math.NaN()), float(0) == float2(math.Copysign(0, -1)))

	// The keys of a map are compared the same way.
	m := map[any]string{a(): "a"}
	m[b()] = "b"
	fmt.Println(len(m), m[struct{ X, Y int }{1, 2}])
	delete(m, any(struct{ X, Y int }{1, 2}))
	fmt.Println(len(m))
	seen := map[holder]bool{{a()}: true}
	fmt.Println(seen[holder{b()}], holder{a()} == holder{b()}, [1]any{a()} == [1]any{b()})
	store("go", "tools", 7)
	fmt.Println(load("go", "tools"))
	fmt.Println(load("go", "text"))

	switch a() {
	case b():
		fmt.Println("same")
	default:
		fmt.Println("other")
	}

	fmt.Println(generic(1) == any(struct{ A, B int }{1, 1}), genericEqual("s", "s"), genericEqual(struct{ A, B string }{"s", "s"}, "s"),
		genericEqual(generic(2), 2), genericEqual(generic(int8(2)), 2))

	defer func() { fmt.Println(recover()) }()
	fmt.Println(fn() == any(struct{ F func() }{}))
}
