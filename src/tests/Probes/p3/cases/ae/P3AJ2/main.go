package main

import "fmt"

type Tri [3]int
type Grid [][3]int
type Pair [2][3]int
type Pairs [][2][3]int
type Pt struct{ X, Y int }
type Line [2]struct{ X, Y int }
type Lines [][2]struct{ X, Y int }
type AS [2][]int
type ASs [][2][]int
type W struct {
	Tri
	n int
}
type Cube [2][2][3]int
type Cubes [][2][2][3]int

func main() {
	var ps Pairs
	p := Pair{{1, 2, 3}, {4, 5, 6}}
	ps = append(ps, p)
	p[0][0] = 100
	ps[0][1][2] = 200
	ps = append(ps, p, Pair{})
	p[1][1] = 300
	fmt.Println(ps, p)

	var ls Lines
	l := Line{{1, 2}, {3, 4}}
	ls = append(ls, l)
	l[0].X = 100
	ls[0][1].Y = 200
	fmt.Println(ls, l)

	var as ASs
	a := AS{{1}, {2}}
	as = append(as, a)
	a[0][0] = 100
	a[1] = []int{9}
	as[0][1][0] = 200
	fmt.Println(as, a)

	var g Grid
	w := W{Tri{1, 2, 3}, 1}
	pw := &w
	g = append(g, w.Tri, pw.Tri)
	w.Tri[0] = 100
	g[1][2] = 200
	fmt.Println(g, w)

	var tt [2]Tri
	tt[1] = Tri{7, 8, 9}
	g = append(g, tt[1])
	tt[1][0] = 100
	fmt.Println(g, tt)

	type Loc [3]int
	loc := Loc{4, 4, 4}
	g = append(g, loc)
	loc[1] = 100
	fmt.Println(g, loc)

	var cs Cubes
	c := Cube{{{1, 1, 1}, {2, 2, 2}}, {{3, 3, 3}, {4, 4, 4}}}
	cs = append(cs, c)
	c[1][1][1] = 100
	cs[0][0][0][0] = 200
	fmt.Println(cs, c)

	pp := &p
	ps = append(ps[:0], *pp)
	pp[0][1] = 400
	fmt.Println(ps, p)
}
