// Guards a conversion between two struct types of identical fields where one or
// both are instantiations of a generic type and neither is written over the other.
// A C# conversion operator is declared by one of its two operand types, and a
// generic type can declare one only at its own parameters, so the cast bound
// nothing (CS0030): two generic types of this package, two whose type arguments do
// not correspond, a generic type and a foreign one, and any pair written in a type
// parameter. The converted value must be a copy, so a write to its array field may
// not reach the operand.
package main

import (
	"fmt"

	"GenericStructConversions/gsclib"
)

type A[T any] struct{ V T }

type B[T any] struct{ V T }

// Two has a type parameter its fields do not name.
type Two[K comparable, V any] struct{ V V }

// Plain is not generic, so it hosts the operator for A[int]; the pair is the control.
type Plain struct{ V int }

type Loc[T any] struct{ X, Y T }

// Over is written over A, whose wrapper declares its own operators; the second control.
type Over[T any] A[T]

// Node and Link hold a reference to a type of their own beside a value of T.
type Node[T any] struct {
	Val  T
	Next *Node[T]
	Tags []string
}

type Link[T any] struct {
	Val  T
	Next *Node[T]
	Tags []string
}

type base[T any] struct{ ID T }

type Left[T any] struct {
	base[T]
	Name string
}

type Right[T any] struct {
	base[T]
	Name string
}

func (a A[T]) Get() T { return a.V }

type getter interface{ Get() int }

func toA[T any](b B[T]) A[T] { return A[T](b) }

func toPt[T any](l Loc[T]) gsclib.Pt[T] { return gsclib.Pt[T](l) }

func grid[T any](b B[[2]T]) A[[2]T] { return A[[2]T](b) }

func show(a A[string]) string { return "<" + a.V + ">" }

func main() {
	a := A[int](B[int]{V: 5})
	fmt.Printf("%v %T\n", a, a)
	fmt.Println(Plain(a).V, A[int](Plain{V: 6}).V, A[int](Over[int]{V: 7}).V, Over[int](a).V)
	fmt.Println(A[int](Two[string, int]{V: 8}).V, Two[string, int](a).V, A[int](B[int]{V: 9}).Get())

	fmt.Println(toA(B[string]{V: "s"}).V, toA(B[float64]{V: 1.5}).V, show(A[string](B[string]{V: "arg"})))

	pt := gsclib.Pt[int](Loc[int]{X: 1, Y: 2})
	fmt.Println(pt, Loc[int](pt), gsclib.Raw(Loc[int]{X: 5, Y: 6}), Loc[int](gsclib.Raw{X: 7, Y: 8}))
	fmt.Println(toPt(Loc[string]{X: "x", Y: "y"}))

	n := Node[string]{Val: "head", Next: &Node[string]{Val: "tail"}, Tags: []string{"t"}}
	l := Link[string](n)
	l.Next.Val = "shared"
	l.Val = "copy"
	fmt.Println(n.Val, n.Next.Val, l.Val, Node[string](l).Next.Val, l.Tags)

	r := Right[int](Left[int]{base[int]{ID: 3}, "left"})
	fmt.Println(r.ID, r.Name)

	b := B[[2]int]{V: [2]int{1, 2}}
	c := A[[2]int](b)
	c.V[0] = 9
	d := grid(b)
	d.V[1] = 9
	fmt.Println(b, c, d)

	var g getter = A[int](B[int]{V: 10})
	as := []A[int]{A[int](B[int]{V: 11}), {V: 12}}
	m := map[string]A[int]{"k": A[int](Two[bool, int]{V: 13})}
	fmt.Println(g.Get(), as, m["k"], A[int](B[int]{V: 14}) == a, any(A[int](B[int]{V: 5})) == any(a))

	p := (*A[int])(&B[int]{V: 15})
	p.V++
	fmt.Println(p.V, struct{ V int }(a).V, A[int](struct{ V int }{V: 16}).V)
}
