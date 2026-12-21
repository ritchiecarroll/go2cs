package main

import (
	"fmt"

	"ForeignGenericOpenInterfaceCast/cache"
	"ForeignGenericOpenInterfaceCast/lib"
)

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

// A witness carrier from another package, converted to its generic interface over this function's own type
// parameter: by value and by pointer.
func register[T cache.Object](inf *cache.Informer[T], tag string) {
	inf.AddHandler(cache.HandlerFuncs[T]{
		AddFunc: func(obj T) { fmt.Println(tag, "value add", obj.GetName()) },
	})
	inf.AddHandler(&cache.HandlerFuncs[T]{
		AddFunc: func(obj T) { fmt.Println(tag, "pointer add", obj.GetName()) },
	})
}

// A generic type with no witness, from another package, to its generic interface: by value and by pointer.
func wrap[T any](v T) lib.Getter[T] { return lib.Box[T]{V: v} }

func wrapPointer[T any](v T) lib.Getter[T] { return &lib.Box[T]{V: v} }

// The interface takes the type's SECOND parameter.
func values[K comparable, V any](k K, v V) lib.Valuer[V] { return lib.Pair[K, V]{Key: k, Val: v} }

// A COMPOSITE of the function's type parameter as the type argument, by value and by pointer, and a type whose two
// arguments are the same parameter (the interface takes the second).
func nested[T any](v T) lib.Getter[[]T] { return lib.Box[[]T]{V: []T{v}} }

func keyed[T any](v T) lib.Getter[map[string]T] {
	return &lib.Box[map[string]T]{V: map[string]T{"k": v}}
}

func same[T comparable](v T) lib.Valuer[T] { return lib.Pair[T, T]{Key: v, Val: v} }

// A FUNC type over the function's type parameter as the type argument, by pointer.
func deferred[T any](v T) lib.Getter[func() T] {
	return &lib.Box[func() T]{V: func() T { return v }}
}

func main() {
	inf := &cache.Informer[*pod]{}

	// The closed controls: the same pairs at concrete type arguments, in the same package.
	inf.AddHandler(cache.HandlerFuncs[*pod]{
		AddFunc: func(obj *pod) { fmt.Println("closed value add", obj.GetName()) },
	})
	inf.AddHandler(&cache.HandlerFuncs[*pod]{
		AddFunc: func(obj *pod) { fmt.Println("closed pointer add", obj.GetName()) },
	})

	register(inf, "open")
	inf.Add(&pod{name: "a"})

	var g lib.Getter[int] = lib.Box[int]{V: 1}
	var gp lib.Getter[string] = &lib.Box[string]{V: "one"}
	var pv lib.Valuer[bool] = lib.Pair[string, bool]{Key: "k", Val: true}

	fmt.Println("closed", g.Get(), gp.Get(), pv.Value())
	fmt.Println("open", wrap(7).Get(), wrapPointer("s").Get(), values("k", 2.5).Value())
	fmt.Println("composite", nested(4).Get(), keyed("m").Get()["k"], same(9).Value())
	fmt.Println("func", deferred(5).Get()())
}
