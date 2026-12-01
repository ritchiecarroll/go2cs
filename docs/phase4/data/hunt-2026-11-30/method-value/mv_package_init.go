package main

import "fmt"

type N int

func (n N) Get() N { return n }

type node struct{ kind int }

func (n node) Val() int { return n.kind }

type I interface{ Val() int }

var gs = []node{{1}}
var pf = gs[0].Val
var gn N = 3
var pf2 = gn.Get
var gnode = node{4}
var pf3 = gnode.Val
var ok = true
var pf4 = ok && apply(gs[0].Val)

func apply(f func() int) bool { return f() > 0 }

func main() {
	gs[0].kind = 9
	gn = 8
	gnode.kind = 7
	var fj = gn.Get
	var i I = node{5}
	fi := i.Val
	i = node{6}
	gn = 1
	fmt.Println(pf(), pf2(), pf3(), pf4, fj(), fi())
}
