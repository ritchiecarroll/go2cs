package main

import "fmt"

type names []string
type grid [][2]int
type arr [3]string
type agrid [3][2]int

const second = 1
const third int = 2

type iface interface{ M() int }
type impl int

func (i impl) M() int { return int(i) }

type ifaces []iface
type iarr [4]iface
type idx uint8

const k0 idx = 1

func main() {
	a := names{1: "x"}
	b := grid{1: {1, 2}}
	c := arr{1: "x"}
	d := agrid{1: {1, 2}}
	e := names{second: "x"}
	f := grid{second: {1, 2}}
	g := arr{second: "x"}
	h := agrid{second: {1, 2}}
	i := grid{third: {1, 2}, 0: {3, 4}}
	j := agrid{third: {1, 2}}
	l := ifaces{third: impl(3)}
	m := iarr{third: impl(4), 1: impl(1)}
	n := names{k0: "k", "l"}
	o := &grid{third: {1, 2}}
	q := map[string]grid{"q": {second: {5, 6}}}
	r := []grid{{second: {5, 6}}, {1: {5, 6}}}
	fmt.Println(i, j, l[2].M(), m[2].M(), m[1].M(), m[0] == nil, len(l), n, *o, q, r, len(i[1]), len(r[0][0]), len(r[1][0]))
	fmt.Println(a, b, c, d, e, f, g, h, len(b[0]))
}
