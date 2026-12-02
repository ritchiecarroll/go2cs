package main

import "fmt"

type Pair [2]int

func (p Pair) Name() string { return fmt.Sprint("pair", p[0], p[1]) }

type Box struct{ n int }

func (b Box) Name() string { return fmt.Sprint("box", b.n) }

type namer interface{ Name() string }

// The union beside a method.
type named interface {
	~struct{ n int } | ~[2]int
	Name() string
}

func viaUnion[T named](v T) string {
	var n namer = v
	return n.Name()
}

// A methods-only constraint, for contrast.
func viaMethods[T namer](v T) string {
	var n namer = v
	return n.Name()
}

// One term beside the method (class C's shape), for contrast.
type one interface {
	~[2]int
	Name() string
}

func viaOne[T one](v T) string {
	var n namer = v
	return n.Name()
}

func take(n namer) string { return n.Name() }

// Passed as an interface argument, returned as one, stored in a slice of them, and asserted back.
func passed[T named](v T) string { return take(v) }

func returned[T named](v T) namer { return v }

func stored[T named](v T) string {
	ns := []namer{v}
	a := any(v)
	_, isT := a.(T)
	n2, isN := a.(namer)
	return fmt.Sprint(ns[0].Name(), isT, isN, n2.Name())
}

// The body does not call the method at all.
func unused[T named](v T) string { return fmt.Sprint(v) }

// A zero value and a slice of the type parameter.
func zero[T named]() string {
	var z T
	xs := make([]T, 2)
	return z.Name() + xs[1].Name()
}

func main() {
	fmt.Println(viaUnion(Pair{1, 2}), viaUnion(Box{3}))
	fmt.Println(viaMethods(Pair{1, 2}), viaMethods(Box{3}))
	fmt.Println(viaOne(Pair{1, 2}))
	fmt.Println(passed(Pair{4, 5}), passed(Box{6}))
	fmt.Println(returned(Pair{7, 8}).Name(), returned(Box{9}).Name())
	fmt.Println(stored(Pair{1, 1}), stored(Box{2}))
	fmt.Println(unused(Pair{3, 4}), unused(Box{5}))
	fmt.Println(zero[Pair](), zero[Box]())
}
