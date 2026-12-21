package main

import (
	"fmt"
	"reflect"
	"runtime"

	"ConstraintFuncValue/lib"
	"ConstraintFuncValue/other"
)

type item struct{ n string }

func (i *item) Name() string {
	if i == nil {
		return "<nil>"
	}
	return i.n
}

// own is a same-package generic function under the foreign constraint.
func own[T lib.Namer](x T) string { return "own:" + x.Name() }

func apply(f func(*item) string, x *item) string { return f(x) }

type twin struct{ n string }

func (t *twin) Name() string { return t.n }

func pc(f any) uintptr { return reflect.ValueOf(f).Pointer() }

func main() {
	x, y := &item{"x"}, &item{"y"}
	items := []*item{x, y}

	// Explicit instantiations used as values.
	one := lib.One[*item]
	pick := lib.Pick[*item]
	names := lib.Names[*item]
	mix := lib.Mix[*item]
	walk := lib.Walk[*item]
	mk := lib.Make[*item]
	fmt.Println(one(x), pick(y, x).n, names(x, y), mix(x, y), walk(items), mk(func() *item { return y }))

	// Spread, empty and nil through the variadic value.
	var none []*item
	fmt.Printf("%q %q %q %q\n", names(items...), names(), names(none...), mix(y))

	// Inferred instantiations: a typed variable and an argument.
	var inferred func(*item) string = lib.One
	var variadic func(...*item) string = lib.Names
	fmt.Println(inferred(y), variadic(y, x), apply(lib.One, x), apply(own, y), apply(own[*item], x))

	// The direct calls, for comparison.
	fmt.Println(lib.One(x), lib.Pick(y, x).n, lib.Names(x, y), lib.Mix(x, y), lib.Walk(items), lib.Make(func() *item { return y }))

	// A func value's identity: one function per instantiation, whichever site or package takes it.
	again := lib.One[*item]
	fmt.Println(pc(one) == pc(again), pc(one) == pc(inferred), pc(one) == pc(lib.One[*twin]), pc(lib.Mk) == pc(lib.Mk))
	fmt.Println(runtime.FuncForPC(pc(one)).Name(), runtime.FuncForPC(pc(walk)).Name(), runtime.FuncForPC(pc(own[*item])).Name())
	fmt.Println(pc(lib.One[*other.Item]) == pc(other.Taken()), other.Taken()(&other.Item{N: "o"}))

	registry := []func(*item) string{func(x *item) string { return x.n }, lib.One[*item]}
	found := -1
	for i, f := range registry {
		if pc(f) == pc(one) {
			found = i
		}
	}
	fmt.Println(found)

	// An explicit instantiation CALLED is a call, not a value.
	fmt.Println(lib.One[*item](x), lib.Pick[*item](x, y).n)
	fmt.Println((lib.One[*item])(y), lib.One[*item](nil), one(nil))
}
