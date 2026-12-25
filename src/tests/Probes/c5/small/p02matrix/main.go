package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type Matrix [][]float64
type Vec []float64
type Grid [8][8]rune
type Cell struct{ Row, Col int }
type Board struct {
	cells [3][3]byte
	turn  byte
	moves int
}

func New(r, c int) Matrix {
	m := make(Matrix, r)
	backing := make([]float64, r*c)
	for i := range m {
		m[i], backing = backing[:c:c], backing[c:]
	}
	return m
}
func (m Matrix) Mul(o Matrix) (Matrix, error) {
	if len(m[0]) != len(o) {
		return nil, errors.New("shape")
	}
	res := New(len(m), len(o[0]))
	for i := range m {
		for j := range o[0] {
			for k := range o {
				res[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return res, nil
}
func (m Matrix) T() Matrix {
	t := New(len(m[0]), len(m))
	for i, row := range m {
		for j, v := range row {
			t[j][i] = v
		}
	}
	return t
}
func (v Vec) Norm() float64 {
	var s float64
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s)
}
func (v Vec) Add(w Vec) Vec {
	r := append(Vec(nil), v...)
	for i := range w {
		r[i] += w[i]
	}
	return r
}
func (g *Grid) Fill(r rune) {
	for i := range g {
		for j := range g[i] {
			g[i][j] = r
		}
	}
}
func (g Grid) String() string {
	var sb strings.Builder
	for _, row := range g {
		sb.WriteString(string(row[:]))
		sb.WriteByte('\n')
	}
	return sb.String()
}
func (c Cell) Neighbors() (out []Cell) {
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			n := Cell{c.Row + dr, c.Col + dc}
			if n.Row < 0 || n.Col < 0 || n.Row >= 8 || n.Col >= 8 {
				continue
			}
			out = append(out, n)
		}
	}
	return
}
func life(live map[Cell]bool) map[Cell]bool {
	counts := map[Cell]int{}
	for c := range live {
		for _, n := range c.Neighbors() {
			counts[n]++
		}
	}
	next := map[Cell]bool{}
	for c, n := range counts {
		if n == 3 || n == 2 && live[c] {
			next[c] = true
		}
	}
	return next
}
func (b *Board) Play(r, c int) (won bool, err error) {
	if b.cells[r][c] != 0 {
		return false, fmt.Errorf("cell %d,%d taken by %c", r, c, b.cells[r][c])
	}
	if b.turn == 0 {
		b.turn = 'X'
	}
	b.cells[r][c] = b.turn
	b.moves++
	lines := [...][3][2]int{{{0, 0}, {0, 1}, {0, 2}}, {{0, 0}, {1, 1}, {2, 2}}, {{0, 0}, {1, 0}, {2, 0}}}
	for _, l := range lines {
		if b.cells[l[0][0]][l[0][1]] == b.turn && b.cells[l[1][0]][l[1][1]] == b.turn && b.cells[l[2][0]][l[2][1]] == b.turn {
			return true, nil
		}
	}
	b.turn ^= 'X' ^ 'O'
	return
}
func spiral(n int) [][]int {
	g := make([][]int, n)
	for i := range g {
		g[i] = make([]int, n)
	}
	dirs := [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	r, c, d := 0, 0, 0
	for k := 1; k <= n*n; k++ {
		g[r][c] = k
		nr, nc := r+dirs[d][0], c+dirs[d][1]
		if nr < 0 || nr >= n || nc < 0 || nc >= n || g[nr][nc] != 0 {
			d = (d + 1) % 4
			nr, nc = r+dirs[d][0], c+dirs[d][1]
		}
		r, c = nr, nc
	}
	return g
}

func main() {
	a := Matrix{{1, 2}, {3, 4}, {5, 6}}
	p, err := a.Mul(a.T())
	fmt.Println(p, err)
	_, err = a.Mul(a)
	fmt.Println(err)
	v := Vec{3, 4}
	w := v.Add(Vec{1, 1})
	fmt.Println(v.Norm(), v, w, Vec(a[0]).Norm())
	var g Grid
	g.Fill('.')
	g[1][2] = '#'
	g[Cell{2, 3}.Row][Cell{2, 3}.Col]++
	h := g
	h[0][0] = '@'
	fmt.Print(g, g == h, "\n")
	fmt.Println(strings.Count(h.String(), "@"), len(g), len(g[0]))
	live := map[Cell]bool{{1, 2}: true, {2, 2}: true, {3, 2}: true}
	live = life(live)
	fmt.Println(live, len(life(live)))
	b := new(Board)
	for _, mv := range [][2]int{{0, 0}, {0, 1}, {1, 1}, {0, 1}, {0, 2}, {2, 2}} {
		won, err := b.Play(mv[0], mv[1])
		fmt.Print(won, " ", err, "; ")
	}
	fmt.Println(b.moves, string(b.turn))
	fmt.Printf("%q\n", b.cells)
	for _, row := range spiral(4) {
		for _, x := range row {
			fmt.Printf("%3d", x)
		}
		fmt.Println()
	}
	tri := [][]int{{1}}
	for len(tri) < 6 {
		last := tri[len(tri)-1]
		row := make([]int, len(last)+1)
		row[0], row[len(row)-1] = 1, 1
		for i := 1; i < len(last); i++ {
			row[i] = last[i-1] + last[i]
		}
		tri = append(tri, row)
	}
	fmt.Println(tri)
	cube := [2][2][2]int{}
	cube[1][0][1] = 7
	c2 := cube
	c2[1][0][1]--
	c2[0] = c2[1]
	fmt.Println(cube, c2, cube != c2)
	sum := 0
	for _, plane := range c2 {
		for _, row := range plane {
			for _, x := range row {
				sum += x
			}
		}
	}
	fmt.Println(sum)
}
