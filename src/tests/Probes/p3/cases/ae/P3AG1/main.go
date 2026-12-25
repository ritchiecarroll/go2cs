package main

import "fmt"

const c = 3

type Ints []int
type Names []string
type Name string
type Bytes []byte
type Tri [3]int
type Grid [][3]int
type Row []int
type Rows [][]int
type U64s []uint64
type Flag bool
type Flags []Flag
type Fns []func() int

func sumInts() int {
	var is Ints
	is = append(is, 1+2, c)
	is = append(is, 1<<4)
	n := 0
	for _, v := range is {
		n += v
	}
	return n
}

func lenNames() int {
	var ns Names
	ns = append(ns, "a", "")
	return len(ns[0]) + len(ns[1]) + len(ns)
}

func sumBytes() int {
	var bs Bytes
	bs = append(bs, 'a'+1, 1+2, c)
	return int(bs[0]) + int(bs[1]) + int(bs[2])
}

func gridMid(t Tri) int {
	var g Grid
	g = append(g, t)
	t[1] = 50
	return g[0][1]
}

func rowsLen(r Row) int {
	var rs Rows
	rs = append(rs, r)
	r[0] = 9
	return rs[0][0] + len(rs)
}

func u64s() uint64 {
	var us U64s
	us = append(us, 1+2, 1<<40)
	return us[0] + us[1]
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

func unnamedU() uint {
	var us []uint
	us = append(us, 1+2, 'a'+1)
	return us[0] + us[1]
}

func names2() int {
	var ns []Name
	ns = append(ns, "a", "")
	return len(ns[1]) + len(ns)
}

func main() {
	fmt.Println(sumInts(), lenNames(), sumBytes(), gridMid(Tri{1, 2, 3}), rowsLen(Row{1}), u64s(), flags(3), fnsCall(), unnamedU(), names2())
}
