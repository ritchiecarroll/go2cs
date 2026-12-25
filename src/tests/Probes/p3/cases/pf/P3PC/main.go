package main

import (
	"fmt"

	"P3PC/lib"
)

type inner struct {
	Val  int
	Name string
}
type near struct{ inner }

// 1. An instantiation of the library's generic struct: Val at three, near's at two.
type both struct {
	lib.GFar[int]
	near
}

// 2. Only the instantiation.
type only struct{ lib.GFar[[]int] }

// 3. A generic struct of the program's over the library's.
type Inner[T any] struct {
	Val  T
	Name string
}
type Near[T any] struct{ Inner[T] }
type Both[T any] struct {
	lib.GFar[T]
	Near[T]
}

// 4. A pointer to an instantiation, and the library's own pointer embed.
type pboth struct {
	*lib.GFar[string]
	near
}
type gp struct {
	lib.GPFar[int]
	near
}

// 5. The program's Val at four.
type i1 struct{ Val int }
type i2 struct{ i1 }
type i3 struct{ i2 }
type n4 struct{ i3 }
type deepOwn struct {
	lib.GFar[int]
	n4
}

// 6. Two type parameters: Pair's Key at one, Val at four; near's Val at two.
type pairNear struct {
	lib.Pair[string, int]
	near
}
type pairOnly struct{ lib.Pair[string, float64] }

func main() {
	var b both
	b.GFar.Val, b.near.Val = 1, 2
	b.GFar.Name, b.near.Name = "far", "near"
	b.Val += 10
	b.Name += " w"
	p := &b.Val
	*p *= 2
	fmt.Println("1", b.Val, b.GFar.Val, b.near.Val, b.Name, b.GFar.Name, b.Get())

	var o only
	o.Val = append(o.Val, 1, 2)
	o.Name = "only"
	fmt.Println("2", o.Val, o.GFar.GMid.GArgs.Val, o.Name, o.Get())

	var g Both[string]
	g.GFar.Val, g.Near.Val = "gfar", "gnear"
	g.Val += " w"
	g.Name = "n"
	fmt.Println("3", g.Val, g.GFar.Val, g.Near.Val, g.Near.Name, g.GFar.Name == "", g.Get())

	pb := pboth{GFar: &lib.GFar[string]{}}
	pb.GFar.Val = "pfar"
	pb.near.Val = 3
	pb.Val++
	pb.Name = "pn"
	fmt.Println("4", pb.Val, pb.GFar.Val, pb.near.Name, pb.GFar.Name == "", pb.Get())

	g2 := gp{GPFar: lib.GPFar[int]{GMid: &lib.GMid[int]{}}}
	g2.GPFar.Val = 5
	g2.Val += 7
	fmt.Println("4", g2.Val, g2.GPFar.Val, g2.near.Val, g2.Get())

	var d deepOwn
	d.GFar.Val, d.n4.Val = 1, 4
	d.Val += 100
	fmt.Println("5", d.Val, d.GFar.Val, d.n4.Val)

	var pn pairNear
	pn.Key = "k"
	pn.Pair.Val, pn.near.Val = 1, 2
	pn.Val += 10
	fmt.Println("6", pn.Key, pn.Val, pn.Pair.Val, pn.near.Val, pn.Get())

	var po pairOnly
	po.Key, po.Val, po.Name = "k2", 1.5, "po"
	fmt.Println("6", po.Key, po.Val, po.Name, po.Get())
}
