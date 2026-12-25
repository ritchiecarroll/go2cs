package main

import (
	"fmt"

	"P3BC/lib"
	"P3BC/mid"
)

type MyKey lib.Key
type Far mid.Mid
type MyChain lib.Chain
type MyPair lib.Pair[int]
type GenOver[T any] lib.Pair[T]

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	lk := lib.Make(1)
	k := MyKey(lk)
	lk.Set(0, 9)
	back := lib.Key(k)
	k[1] = 8
	line(1, lk, k, back, lib.Key(k).Sum(), back.Sum(), MyKey(back) == k, lib.Key(k) == lk)

	m := mid.Mid(lk)
	f := Far(m)
	m.Bump()
	f[3] = 0
	line(2, m, f, mid.Mid(f).Twice(), Far(m.Twice()), lib.Key(m), MyKey(lib.Key(mid.Mid(f))))

	c := MyChain(lib.Chain(lk))
	lc := lib.Chain(c)
	c[0] = 4
	line(3, c, lc, lc.First(), lib.Chain(c).First(), lib.Key(lib.Chain(c)).Sum())

	p := lib.Pair[int]{1, 2}
	mp := MyPair(p)
	p[0] = 5
	g := GenOver[int](p)
	g[1] = 6
	gs := GenOver[string]{"x", "y"}
	line(4, p, mp, g, lib.Pair[int](mp), lib.Pair[int](g), gs, lib.Pair[string](gs)[1], len(gs))
}
