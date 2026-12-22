package main

import (
	"fmt"
	"reflect"
	"runtime"
)

type Fn func(int) int

type T struct{ n int }

func (t T) Add(x int) int { return t.n + x }

func plain(x int) int { return x + 1 }

func other(x int) int { return x * 2 }

func gen[V any](x V) V { return x }

func pc(f any) uintptr { return reflect.ValueOf(f).Pointer() }

func name(f any) string { return runtime.FuncForPC(pc(f)).Name() }

func main() {
	// A func variable converted to a defined func type is the same function.
	plainVar := plain
	otherVar := other
	fmt.Println(pc(Fn(plainVar)) == pc(plain), pc(Fn(otherVar)) == pc(other))
	fmt.Println(pc(Fn(plainVar)) == pc(Fn(otherVar)))
	fmt.Println(name(Fn(plainVar)), name(Fn(otherVar)))

	// And back to the unnamed signature, and through a second defined type.
	type Again Fn
	f := Fn(plainVar)
	fmt.Println(pc((func(int) int)(f)) == pc(plain), pc(Again(f)) == pc(plain))

	// A generic instantiation, a closure and a method value keep their identity too.
	g := gen[int]
	c := func(x int) int { return x - 1 }
	m := T{n: 3}.Add
	fmt.Println(pc(Fn(g)) == pc(g), pc(Fn(c)) == pc(c), pc(Fn(m)) == pc(m))

	// A map keyed by the pointer sees one function per function.
	seen := map[uintptr]string{}
	for _, f := range []Fn{Fn(plainVar), plain, Fn(otherVar), other} {
		seen[pc(f)] = name(f)
	}
	fmt.Println(len(seen))

	// Calls give Go's results.
	fmt.Println(Fn(plainVar)(4), Fn(otherVar)(4), Fn(g)(4), Fn(c)(4), Fn(m)(4))
}
