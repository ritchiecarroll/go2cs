package main

import "fmt"

type A struct{ X, Y int }
type B A
type C B
type D C

type N []int
type O N
type P O

type M map[string]int
type M2 M
type M3 M2

type I int
type J I
type K J

type R [2]int
type R2 R
type R3 R2

type F func(int) int
type F2 F
type F3 F2

type H struct{ next *H3 }
type H2 H
type H3 H2

func main() {
	b := B{1, 2}
	c := C{X: 3}
	d := &D{4, 5}
	var z D
	z.X = 9
	fmt.Println(b, c, *d, z, A(c), B(c), C(b), D(b), C(*d) == c)
	fmt.Printf("%T %T %T\n", b, c, d)
	fmt.Println(N{1}, O{2}, P{3}, N(P{3}), P(N{4}), append(P{1}, 2))
	fmt.Println(M{"a": 1}, M2{"a": 1}, M3{"a": 1}, M(M3{"b": 2}))
	fmt.Println(I(1), J(2), K(3), K(I(1)))
	fmt.Println(R{1}, R2{1, 2}, R3{1: 3}, R(R3{4}))
	f := F3(func(x int) int { return x + 1 })
	fmt.Println(f(1), F(f)(2), F2(f)(3))
	h := H{&H3{&H3{}}}
	fmt.Println(h.next.next.next == nil, H2(h).next != nil)
	cs := []C{{1, 2}, {Y: 3}}
	cp := []*C{{1, 2}}
	cm := map[C]D{{1, 2}: {3, 4}}
	fmt.Println(cs, *cp[0], cm)
	fmt.Println(new(D).X, D{} == z)
}
