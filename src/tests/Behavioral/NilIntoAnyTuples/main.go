package main

import (
	"errors"
	"fmt"
)

// A nil pointer or func that a multi-value expression gives to a variable of type any keeps its type: the any is not nil.

type T struct{ n int }

func f() (*T, error) { return nil, errors.New("e") }

func one() *T { return nil }

func two(x any, err error) bool { return x == nil }

func ret() (any, error) { return f() }

type box struct {
	v any
	e error
}

func main() {
	var key any
	var err error
	key, err = f()
	fmt.Println("assign", key == nil, err)
	key = one()
	fmt.Println("single", key == nil)
	x, err := ret()
	fmt.Println("return", x == nil, err)
	fmt.Println("spread", two(f()))
	var b box
	b.v, b.e = f()
	fmt.Println("field", b.v == nil, b.e)
	m := map[string]any{}
	m["a"], err = f()
	fmt.Println("map", m["a"] == nil, len(m))
	var v, e any = f()
	fmt.Println("var", v == nil, e == nil)
	mt := map[int]*T{}
	var ok bool
	key, ok = mt[1]
	fmt.Println("commaok", key == nil, ok)
	key, err = one(), nil
	fmt.Println("parallel", key == nil)
	s := []any{1}
	s[0], err = f()
	fmt.Println("elem", s[0] == nil)
	more()
	kinds()
}

func pairs(yield func(int, *T) bool) { yield(1, nil) }

type Any interface{}

func fn2() (func(), int) { return nil, 1 }

func gen[P any](p P) (P, error) { return p, nil }

func genAny[P any](p P) any {
	var x any
	var err error
	x, err = gen(p)
	_ = err
	return x
}

func more() {
	var v, k any
	for _, v = range []*T{nil} {
		fmt.Println("range", v == nil)
	}
	for k, v = range map[*T]*T{nil: nil} {
		fmt.Println("rangemap", k == nil, v == nil)
	}
	for k, v = range pairs {
		fmt.Println("rangefunc", k, v == nil)
	}
	var a Any
	var n int
	a, n = fn2()
	fmt.Println("func", a == nil, n)
	fmt.Println("generic", genAny[*T](nil) == nil, genAny[error](nil) == nil, genAny(3))
	c := make(chan *T, 2)
	c <- nil
	var ok bool
	v, ok = <-c
	fmt.Println("recv", v == nil, ok)
	var i any = (*T)(nil)
	v, ok = i.(*T)
	fmt.Println("assert", v == nil, ok)
	s := []any{1, 2}
	j := 0
	for s[j], n = tn(); n < 2; s[j], n = tn() {
		fmt.Println("for", s[j] == nil)
		j++
	}
	if v, n = tn(); v == nil {
		fmt.Println("if nil")
	}
	switch v, n = tn(); v {
	case nil:
		fmt.Println("switch nil")
	case (*T)(nil):
		fmt.Println("switch typed nil")
	}
	func() {
		v, n = tn()
	}()
	fmt.Println("closure", v == nil)
}

var count int

func tn() (*T, int) { count++; return nil, count }
