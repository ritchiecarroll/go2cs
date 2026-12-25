package main

import "fmt"

type node struct{ v int }

// A generic TYPE's exact pointer parameter is not erased.
type cell[P *T, T any] struct {
	p  P
	ps []P
}

func (c cell[P, T]) get() T {
	q := (*T)(c.p)
	return *q
}

func (c *cell[P, T]) set(q *T) { c.p = q }

func (c *cell[P, T]) put(t T) {
	q := (*T)(c.p)
	*q = t
}

func (c *cell[P, T]) fresh() { c.p = new(T) }

func (c *cell[P, T]) addr(t T) { c.p = &t }

func (c cell[P, T]) core() *T { return c.p }

func (c cell[P, T]) conv() *T { return (*T)(c.p) }

func (c cell[P, T]) isNil() bool { return c.p == nil }

func (c cell[P, T]) same(q *T) bool { return c.p == q }

func (c *cell[P, T]) push(q *T) { c.ps = append(c.ps, q) }

func (c cell[P, T]) any() any { return c.p }

func (c *cell[P, T]) clear() { c.p = nil }

func (c cell[P, T]) local() T {
	var p P = c.p
	q := p
	return *q
}

func takes[T any](q *T) T { return *q }

func (c cell[P, T]) pass() T { return takes(c.p) }

func mk[P *T, T any](q *T) cell[P, T] { return cell[P, T]{p: q} }

func main() {
	n := &node{v: 7}
	var c cell[*node, node]
	fmt.Println(c.isNil(), c.same(nil))
	c.set(n)
	fmt.Println(c.get().v, c.core() == n, c.conv() == n, c.isNil(), c.same(n))
	c.put(node{v: 8})
	fmt.Println(n.v, c.local().v, c.pass().v)
	c.fresh()
	fmt.Println(c.get().v, c.same(n))
	c.addr(node{v: 9})
	fmt.Println(c.get().v)
	c.push(n)
	c.push(nil)
	fmt.Println(len(c.ps), c.ps[0] == n, c.ps[1] == nil)
	fmt.Printf("%T\n", c.any())
	c.clear()
	fmt.Println(c.isNil())
	d := mk[*node](n)
	fmt.Println(d.get().v)
	var i cell[*int, int]
	x := 5
	i.set(&x)
	i.put(i.get() + 1)
	fmt.Println(x)
}
