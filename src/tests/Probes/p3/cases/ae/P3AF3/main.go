package main

import (
	"errors"
	"fmt"
)

type H func(int) int
type Hs []H
type Vs []func()
type Ps []func() *int
type Ss []func() []int
type As []func() any
type Es []func() error
type Ts []func(int) int

type myErr struct{}

func (myErr) Error() string { return "e" }

func main() {
	n := 0
	var hs Hs
	hs = append(hs, func(x int) int { return x + 1 }, func(x int) int { return 2 })
	var vs Vs
	vs = append(vs, func() { n++ })
	var ps Ps
	ps = append(ps, func() *int { return nil })
	ps = append(ps, func() *int { return &n })
	var ss Ss
	ss = append(ss, func() []int { return nil })
	var as As
	as = append(as, func() any { return nil })
	as = append(as, func() any { return n })
	var es Es
	es = append(es, func() error { return nil })
	es = append(es, func() error { return errors.New("x") })
	es = append(es, func() error { return myErr{} })
	var ts Ts
	ts = append(ts, func(x int) int { return x + 1 })
	ts = append(ts, func(x int) int { return 2 })
	vs[0]()
	fmt.Println(hs[0](1), hs[1](1), n, ps[0]() == nil, *ps[1](), ss[0]() == nil, as[0]() == nil, as[1](), es[0]() == nil, es[1](), es[2](), ts[0](1), ts[1](1))
}
