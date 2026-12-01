package main

import "fmt"

type node struct{ kind int }

func (n *node) PVal() int { return n.kind }
func (n node) Val() int   { return n.kind }

type srv struct{ name string }

func (s srv) Close() { fmt.Println("close", s.name) }

func newSrv() srv   { fmt.Println("new"); return srv{"a"} }
func mkp() *node    { fmt.Println("mkp"); return &node{1} }
func twice(f func() int) int { return f() + f() }

func main() {
	var k func() int
	keep := func(f func() int) { k = f }
	var cleanup []func()
	later := func(f func()) { cleanup = append(cleanup, f) }

	fmt.Println(twice(mkp().PVal))
	fmt.Println(twice(mkp().Val))

	s := []node{{1}}
	keep(s[0].PVal)
	s = []node{{9}}
	fmt.Println(k())

	later(newSrv().Close)
	fmt.Println("body")
	for _, f := range cleanup {
		f()
	}
}
