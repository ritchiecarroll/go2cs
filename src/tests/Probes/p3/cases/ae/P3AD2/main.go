package main

import "fmt"

const c = 3

type Tri [3]int
type Row []int
type RowA = Row
type Rows [][]int
type List[T any] []T
type Names []string
type Ints []int
type Bytes []byte
type Grid [][3]int

func (l *List[T]) Push(v T) { *l = append(*l, v) }

func app[S ~[]E, E any](s S, e E) S { return append(s, e) }
func addc[S ~[]int](s S) S          { return append(s, 1+2, c) }
func rowIn[R ~[]int](x R) Rows      { var rows Rows; rows = append(rows, x); return rows }

func sum() int {
	var is Ints
	is = append(is, 1+2, c)
	n := 0
	for _, v := range is {
		n += v
	}
	return n
}

func emptyLen() int {
	var ns Names
	ns = append(ns, "a", "")
	return len(ns[1]) + len(ns)
}

func bsum() int {
	var bs Bytes
	bs = append(bs, 'a'+1, 1+2)
	return int(bs[0]) + int(bs[1])
}

func gmid(t Tri) int {
	var g Grid
	g = append(g, t)
	t[1] = 50
	return g[0][1]
}

func main() {
	var rows Rows
	var ra RowA = Row{1, 2}
	rows = append(rows, ra)
	ra[0] = 7
	fmt.Println(rows)
	var l List[int]
	l = append(l, 1+2, c)
	l.Push(4)
	var ls List[string]
	ls = append(ls, "a", "", "b"+"c")
	var lb List[byte]
	lb = append(lb, 'a'+1, 2)
	var lt List[[3]int]
	t := Tri{1, 2, 3}
	lt = append(lt, t)
	t[0] = 9
	var lr List[[]int]
	r := Row{5, 6}
	lr = append(lr, r, nil)
	r[0] = 8
	fmt.Printf("%v %q %v %v %v %v\n", l, ls, lb, lt, lr, lr[1] == nil)
	fmt.Println(app(Ints{1}, 2), app(Names{"x"}, ""), addc(Ints{}), rowIn(Row{1}), rowIn([]int{2}))
	fmt.Println(sum(), emptyLen(), bsum(), gmid(Tri{1, 2, 3}))
}
