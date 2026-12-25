package main

import (
	"cmp"
	"fmt"
	"maps"
	"math/bits"
	"slices"
	"strings"
)

const W, H = 6, 4

type Cell byte

type Grid [H][W]Cell

type Pos struct{ R, C int }

func (p Pos) Add(q Pos) Pos { return Pos{p.R + q.R, p.C + q.C} }

var dirs = [...]Pos{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

func (g Grid) With(p Pos, c Cell) Grid { g[p.R][p.C] = c; return g }
func (g *Grid) Set(p Pos, c Cell)      { g[p.R][p.C] = c }
func (g Grid) String() string {
	var sb strings.Builder
	for _, row := range g {
		for _, c := range row {
			if c == 0 {
				c = '.'
			}
			sb.WriteByte(byte(c))
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (g *Grid) at(p Pos) (*Cell, bool) {
	if p.R < 0 || p.R >= H || p.C < 0 || p.C >= len(g[0]) {
		return nil, false
	}
	return &g[p.R][p.C], true
}

func bfs(g Grid, from, to Pos) (path []Pos) {
	prev := map[Pos]Pos{from: from}
	q := []Pos{from}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur == to {
			for p := to; p != from; p = prev[p] {
				path = append(path, p)
			}
			slices.Reverse(path)
			return append([]Pos{from}, path...)
		}
		for _, d := range dirs {
			n := cur.Add(d)
			if c, ok := g.at(n); !ok || *c == '#' {
				continue
			}
			if _, seen := prev[n]; !seen {
				prev[n] = cur
				q = append(q, n)
			}
		}
	}
	return nil
}

type Matrix [][]float64

func (m Matrix) Mul(o Matrix) Matrix {
	r := make(Matrix, len(m))
	for i := range r {
		r[i] = make([]float64, len(o[0]))
		for j := range r[i] {
			for k, v := range m[i] {
				r[i][j] += v * o[k][j]
			}
		}
	}
	return r
}

type Bits uint16

func (b *Bits) Set(i int) *Bits { *b |= 1 << i; return b }
func (b Bits) Each(f func(int)) {
	for x := uint16(b); x != 0; x &= x - 1 {
		f(bits.TrailingZeros16(x))
	}
}

func main() {
	var g Grid
	for r := range 3 {
		g.Set(Pos{r, 2}, '#')
	}
	h := g.With(Pos{3, 2}, '#')
	fmt.Print(g, h)
	fmt.Println(g == h, len(bfs(g, Pos{}, Pos{0, 5})), bfs(h, Pos{}, Pos{0, 5}) == nil)
	hist := []Grid{g}
	for i, p := range bfs(g, Pos{0, 0}, Pos{0, 5}) {
		g.Set(p, Cell('a'+i%26))
		hist = append(hist, g)
	}
	fmt.Print(hist[3], hist[len(hist)-1])
	seen := map[Grid]int{}
	for i, x := range hist {
		seen[x] = i
	}
	fmt.Println(len(seen), seen[g], seen[Grid{}])
	m := Matrix{{1, 2}, {3, 4}}
	fmt.Println(m.Mul(m), Matrix{{0.5}, {1.5}})
	var b Bits
	b.Set(3).Set(9).Set(15)
	b.Each(func(i int) { fmt.Print(i, " ") })
	fmt.Printf("%016b %#x %d\n", b, b, ^b)
	words := strings.Fields("the quick brown fox jumps over the lazy dog the end")
	count := map[string]int{}
	for _, w := range words {
		count[w]++
	}
	type kv = struct {
		k string
		v int
	}
	var kvs []kv
	for k, v := range maps.All(count) {
		kvs = append(kvs, kv{k, v})
	}
	slices.SortFunc(kvs, func(a, b kv) int { return cmp.Or(-cmp.Compare(a.v, b.v), strings.Compare(a.k, b.k)) })
	fmt.Println(kvs[:3], slices.MaxFunc(kvs, func(a, b kv) int { return cmp.Compare(len(a.k), len(b.k)) }))
	byLen := map[int][]string{}
	for w := range maps.Keys(count) {
		byLen[len(w)] = append(byLen[len(w)], w)
	}
	for _, n := range slices.Sorted(maps.Keys(byLen)) {
		slices.Sort(byLen[n])
		fmt.Println(n, byLen[n])
	}
	for c := range slices.Chunk(words, 4) {
		fmt.Println(len(c), cap(c), c)
	}
	var u8 uint8 = 250
	var i8 int8 = -128
	u8 += 10
	fmt.Println(u8, -i8, i8/-1, 7>>1, -7>>1, -7/2, -7%3, 1<<u8, uint32(1)<<31)
outer:
	for i := 0; ; i++ {
		switch {
		case i%2 == 0:
			continue outer
		case i > 6:
			break outer
		default:
			fmt.Print(i, ",")
		}
	}
	fmt.Println()
}
