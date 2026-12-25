package main

import "fmt"

type Names []string
type Tri [3]int
type Grid [][3]int
type Row []int
type Rows [][]int
type Flag bool
type Flags []Flag
type Fns []func() int
type M map[string]int
type Ms []map[string]int

func lenNames() int {
	var ns Names
	ns = append(ns, "a", "")
	return len(ns[0]) + len(ns[1]) + len(ns)
}

func gridMid(t Tri) int {
	var g Grid
	g = append(g, t)
	t[1] = 50
	g[0][2] = 60
	return g[0][1] + t[2]
}

func rowsLen(r Row) int {
	var rs Rows
	var nr Row
	rs = append(rs, r, nr)
	r[0] = 9
	n := 0
	if rs[1] == nil {
		n = 100
	}
	return rs[0][0] + len(rs) + n
}

func flags(x int) bool {
	var fl Flags
	fl = append(fl, x > 2, true)
	return bool(fl[0]) && bool(fl[1])
}

func fnsCall() int {
	var fns Fns
	fns = append(fns, func() int { return 1 })
	return fns[0]()
}

func maps(m M) int {
	var ms Ms
	var nm M
	ms = append(ms, m, nm)
	m["z"] = 5
	n := 0
	if ms[1] == nil {
		n = 100
	}
	return len(ms[0]) + n
}

func main() {
	fmt.Println(lenNames(), gridMid(Tri{1, 2, 3}), rowsLen(Row{1}), flags(3), fnsCall(), maps(M{"a": 1}))
}
