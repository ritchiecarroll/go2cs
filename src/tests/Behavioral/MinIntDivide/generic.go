package main

import (
	"fmt"
	"math"
)

type signed interface {
	~int | ~int32 | ~int64 | ~uint8
}

type cplx interface{ ~complex64 | ~complex128 }

type counter struct{ n int }

func (c *counter) next() int { c.n++; return c.n - 1 }

type parted[T any] struct {
	v  T
	xs []T
	a  [2]T
}

func (h *parted[T]) at(c *counter) *parted[T] { c.next(); return h }

// A compound division in generic code on a target whose index or operand is a call: the target is evaluated once, and
// the value is Go's, for a complex type parameter (issue 51) and for the smallest integer by -1.
func quoAssign[T signed](x, b T) {
	c := &counter{}
	xs := []T{x, x, x}
	xs[c.next()] /= b
	xs[c.next()] %= b
	xs[len(xs)-1] /= b
	p := &x
	ptr := func() *T { c.next(); return p }
	*ptr() /= b
	h := &parted[T]{v: x, xs: xs, a: [2]T{x, x}}
	h.at(c).v %= b
	h.at(c).xs[2] /= b
	h.at(c).a[1] /= b
	m := map[int]T{0: x, c.n: xs[2]}
	m[c.next()] /= b
	key := &counter{}
	m[key.next()] %= b
	fmt.Println(xs, x, h.v, h.a, m, c.n, key.n)
}

func quoAssignIn[S ~[]T, M ~map[int]T, T signed](s S, m M, b T) {
	c := &counter{}
	s[c.next()] /= b
	s[c.next()] %= b
	m[c.next()] /= b
	m[c.next()] %= b
	fmt.Println(s, m, c.n)
}

func quoAssignComplex[T cplx](b T) {
	c := &counter{}
	x := T(complex(1, 0))
	xs := []T{x, x, T(complex(3, 4))}
	xs[c.next()] /= b
	p := &xs[c.next()]
	*p /= b
	h := &parted[T]{v: x, a: [2]T{x, x}}
	h.at(c).v /= b
	h.at(c).a[1] /= b
	m := map[int]T{c.n: x}
	m[c.next()] /= b
	fmt.Println(xs, h.v, h.a, m, c.n)
}

func genericCompound() {
	quoAssign(math.MinInt, -1)
	quoAssign[int64](math.MinInt64, -1)
	quoAssign[int32](math.MinInt32, -1)
	quoAssign[uint8](200, 7)
	quoAssign(id(math.MinInt), -1)
	quoAssign(-17, 5)
	quoAssignIn(ids{math.MinInt, 7}, map[int]id{2: math.MinInt, 3: math.MinInt}, -1)
	quoAssignIn([]int32{math.MinInt32, 7}, byKey{2: math.MinInt32, 3: math.MinInt32}, -1)
	quoAssignComplex(complex128(0))
	quoAssignComplex(complex64(0))
	quoAssignComplex(named(0))
	quoAssignComplex(complex(1, 1))
	quoAssignComplex(complex(math.Inf(1), 0))

	defer func() { fmt.Println(recover()) }()
	quoAssign(5, 0)
}

type (
	id    int
	ids   []id
	byKey map[int]int32
	named complex128
)
