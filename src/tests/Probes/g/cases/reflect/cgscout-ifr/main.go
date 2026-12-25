package main

import (
	"encoding/json"
	"fmt"
	"net"
	"slices"
)

type L []int
type E struct{ N int }
type LE []E
type LL L

func full[S ~[]T, T any](s S, a, b, c int) S { return s[a:b:c] }
func two[S ~[]T, T any](s S, a, b int) S     { return s[a:b] }

func main() {
	l := L{1, 2, 3, 4}
	x := l[1:3:3]
	x[0] = 20
	fmt.Println("L", l, x, len(x), cap(x))
	x = append(x, 9)
	x[0] = 21
	fmt.Println("L append", l, x)
	ip := net.IP{1, 2, 3, 4}
	y := ip[:2:3]
	y[0] = 9
	fmt.Println("IP", ip, len(y), cap(y))
	r := json.RawMessage("abcd")
	z := r[1:2:4]
	z[0] = 'X'
	fmt.Println("Raw", string(r), cap(z))
	le := LE{{1}, {2}}
	(&le[:1:1][0]).N = 7
	fmt.Println("LE", le)
	ll := LL{1, 2}
	ll[:1:2][0] = 5
	fmt.Println("LL", ll)
	p := &l
	(*p)[0:1:1][0] = 100
	fmt.Println("ptr", l)

	g := L{1, 2, 3, 4}
	full(g, 0, 2, 3)[0] = 50
	fmt.Println("generic full", g, cap(full(g, 0, 2, 3)))
	two(g, 1, 2)[0] = 51
	fmt.Println("generic two", g)
	c := slices.Clip(g[:2])
	c[1] = 52
	fmt.Println("Clip", g, len(c), cap(c))
	for ch := range slices.Chunk(g, 3) {
		ch[0] = -1
		fmt.Println("chunk", len(ch), cap(ch))
	}
	fmt.Println("Chunk", g)
	d := slices.Delete(g, 0, 1)
	d[0] = 77
	fmt.Println("Delete", g, d)
	i := slices.Insert(g[:2:4], 1, 88)
	fmt.Println("Insert", g, i)
	fmt.Println(slices.Grow(g, 1)[:2], slices.Compact(L{1, 1, 2}))
	var n L
	fmt.Println(n[0:0:0] == nil, full(n, 0, 0, 0) == nil, l[0:0:0] == nil)
}
