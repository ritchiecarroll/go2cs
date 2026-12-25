package main

import (
	"errors"
	"fmt"
)

type F func(int) int

func (f *F) Set(g F) { *f = g }

func (f *F) Ok() bool { return *f != nil }

func (f *F) Name() string { return "F" }

func (f F) Call(a int) int {
	if f == nil {
		return -1
	}
	return f(a)
}

type setter interface {
	Set(F)
	Ok() bool
}

type caller interface{ Call(int) int }

type both interface {
	setter
	caller
}

type opt struct {
	F
	n int
}

func try(n int, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panics", r)
		}
	}()
	f()
}

func main() {
	try(1, func() {
		var f F
		var s setter = &f
		fmt.Println(1, s.Ok())
		s.Set(func(a int) int { return a * 2 })
		fmt.Println(1, s.Ok(), f(4))
	})
	try(2, func() {
		var f F
		x := any(&f)
		s, ok := x.(setter)
		fmt.Println(2, ok, s.Ok())
		s.Set(func(a int) int { return a * 3 })
		fmt.Println(2, s.Ok(), f(4))
	})
	try(3, func() {
		var f F
		var c caller = f
		fmt.Println(3, c.Call(1), c == nil)
		c = &f
		fmt.Println(3, c.Call(1))
		b := any(&f).(both)
		fmt.Println(3, b.Call(2), b.Ok())
		b.Set(func(a int) int { return a * 5 })
		fmt.Println(3, b.Call(2), b.Ok(), c.Call(3))
	})
	try(4, func() {
		p := new(F)
		var s setter = p
		s.Set(func(a int) int { return a * 7 })
		fmt.Println(4, (*p)(1))
		n := any(p).(interface{ Name() string })
		fmt.Println(4, n.Name())
	})
	try(5, func() {
		o := &opt{n: 1}
		var s setter = o
		fmt.Println(5, s.Ok())
		s.Set(func(a int) int { return a * 11 })
		fmt.Println(5, s.Ok(), o.F(1), o.Call(2))
		y := any(o).(both)
		fmt.Println(5, y.Call(3))
	})
	try(6, func() {
		o := &opt{}
		y := any(o).(both)
		fmt.Println(6, y.Ok(), y.Call(3))
		z := any(*o).(caller)
		fmt.Println(6, z.Call(3))
		_, ok := any(*o).(setter)
		fmt.Println(6, ok)
	})
	try(7, func() {
		var np *F
		var s setter = np
		fmt.Println(7, s == nil)
		fmt.Println(7, any(np).(interface{ Name() string }).Name())
		fmt.Println(s.Ok())
	})
	try(8, func() {
		var f F
		h := f.Call
		fmt.Println(8, h(1))
		m := setter.Ok
		fmt.Println(8, m(&f))
		fmt.Println(8, errors.New("x"))
	})
}
