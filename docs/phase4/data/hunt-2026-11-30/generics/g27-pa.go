package main

import "fmt"

type Box[T any] struct{ last *T }

// a: the paired form, then x changed after the store (Go copies at the store)
func (b *Box[T]) Keep(v T, set func(*T)) *T {
	p := new(T)
	*p = v
	set(&v)
	return p
}

// b: x reads p: not paired
func (b *Box[T]) Self(v T) *T {
	p := new(T)
	*p = pick(p, v)
	return p
}

func pick[T any](p *T, v T) T { return v }

// c: a statement between: not paired
func (b *Box[T]) Between(v T) *T {
	p := new(T)
	b.last = p
	*p = v
	return p
}

// d: var form and plain assignment: not `:=`
func (b *Box[T]) VarForm(v T) *T {
	var p = new(T)
	*p = v
	return p
}

func (b *Box[T]) Assign(v T) *T {
	var p *T
	p = new(T)
	*p = v
	return p
}

// e: the pair inside an if body, a case body and a closure
func (b *Box[T]) Nested(v T, n int) *T {
	if n > 0 {
		p := new(T)
		*p = v
		return p
	}
	switch n {
	case 0:
		q := new(T)
		*q = v
		return q
	}
	f := func() *T {
		r := new(T)
		*r = v
		return r
	}
	return f()
}

// f: the store's right side is a call, and p is captured by a later closure
func (b *Box[T]) Call(mk func() T) func() T {
	p := new(T)
	*p = mk()
	return func() T { return *p }
}

// g: the pointer's own address is taken later
func (b *Box[T]) Addr(v T) T {
	p := new(T)
	*p = v
	pp := &p
	return **pp
}

func main() {
	var bi Box[int]
	fmt.Println(*bi.Keep(1, func(p *int) { *p = 9 }))
	var b Box[[2]int]
	fmt.Println(*b.Keep([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println(*b.Nested([2]int{3, 4}, 1), *b.Nested([2]int{5, 6}, 0), *b.Nested([2]int{7, 8}, -1))
	fmt.Println(b.Call(func() [2]int { return [2]int{1, 1} })(), b.Addr([2]int{2, 2}))
	fmt.Println(*bi.Self(4), *bi.Between(5), *bi.VarForm(6), *bi.Assign(7))
}
