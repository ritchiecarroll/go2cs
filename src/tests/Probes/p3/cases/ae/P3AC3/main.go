package main

import "fmt"

type Tri [3]int
type Grid [][3]int
type Row []int
type Rows [][]int
type S struct {
	g  Grid
	rs Rows
}

func (s *S) add(t Tri, r Row) {
	s.g = append(s.g, t)
	s.rs = append(s.rs, r)
}

func grow(g Grid, t Tri) Grid { return append(g, t, t) }

func main() {
	s := &S{}
	t := Tri{1, 2, 3}
	r := Row{4, 5}
	s.add(t, r)
	t[0] = 9
	r[0] = 9
	fmt.Println(s.g, s.rs, t, r)
	g := grow(nil, t)
	g[0][1] = 77
	fmt.Println(g, t)
	var rows Rows
	base := Row{1, 2, 3, 4}
	rows = append(rows, base[:2], base[2:])
	rows[0] = append(rows[0], 50)
	fmt.Println(base, rows, cap(rows[0]), cap(rows[1]))
	func() {
		defer func() { fmt.Println(len(rows), rows[2] == nil) }()
		var nr Row
		rows = append(rows, nr)
	}()
	ch := make(chan Grid, 1)
	go func() { ch <- append(Grid(nil), t) }()
	fmt.Println(<-ch)
	arr := [2]Tri{{1, 1, 1}, {2, 2, 2}}
	var g2 Grid
	for _, e := range arr {
		g2 = append(g2, e)
	}
	arr[0][0] = 5
	fmt.Println(g2, arr)
}
