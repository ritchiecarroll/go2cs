package main

import (
	"fmt"
	"strings"
)

var log []string

func w(s string, n int)       { log = append(log, fmt.Sprint(s, n)) }
func i(n int) int             { w("i", n); return n }
func pair(a int) (int, int)   { w("pair", a); return a, a + 1 }
func vs(xs ...int) int        { w("vs", len(xs)); return len(xs) }
func st(n int) []byte         { w("st", n); return []byte{byte('a' + n), 'z'} }
func mp(n int) map[string]int { w("mp", n); return gm }
func wr(b []byte) int         { w("wr", len(b)); b[0] = 'W'; return 7 }

type K struct {
	s string
	n int
}

type T struct{ m map[string]int }

func (t *T) get(n int) *T { w("get", n); return t }

var gm = map[string]int{}

func do(name string, f func()) {
	log = nil
	clear(gm)
	f()
	fmt.Println(name, strings.Join(log, " "), gm)
}

func main() {
	var x, y int
	var ok bool
	pm := &gm
	a := []int{0, 0, 0, 0}
	km := map[K]int{}
	am := map[[2]string]int{}
	bm := map[string][]int{"bz": {1, 2, 3}}
	b := []byte("bz")
	t := &T{m: gm}
	do("1", func() { gm[string(st(1))] = vs(pair(i(2))) })
	do("2", func() { gm[string(st(1))] += vs(pair(i(2))) })
	do("3", func() { gm[string(st(1))]++ })
	do("4", func() { gm[(string(st(1)))] = i(3) + vs(pair(i(2))) })
	do("5", func() { (gm[string(st(1))]) = vs(pair(i(2))) })
	do("6", func() { mp(1)[string(st(1))] = vs(pair(i(2))) })
	do("7", func() { (*pm)[string(st(1))] = vs(pair(i(2))) })
	do("8", func() { km[K{string(st(1)), i(1)}] = vs(pair(i(2))) })
	do("9", func() { am[[2]string{string(st(1)), string(st(2))}] = vs(pair(i(2))) })
	do("10", func() { x, gm[string(st(1))] = i(1), vs(pair(i(2))) })
	do("11", func() { gm[string(st(1))], gm[string(st(2))] = i(1), vs(pair(i(2))) })
	do("12", func() { gm[string(st(1))], x = pair(i(2)) })
	do("13", func() { gm[string(st(1))], ok = gm[string(st(2))] })
	do("14", func() { gm[string(b)] = wr(b) })
	do("15", func() { b = []byte("bz"); x, gm[string(b)] = i(3), wr(b) })
	do("16", func() { b = []byte("bz"); gm[string(b[i(0):])] = wr(b) })
	do("17", func() { a[gm[string(st(1))]] = vs(pair(i(2))) })
	do("18", func() { bm[string(st(1))][i(1)] = vs(pair(i(2))) })
	do("19", func() { x = gm[string(st(1))] + vs(pair(i(2))) })
	do("20", func() { gm[string(st(1))+"q"] = vs(pair(i(2))) })
	do("21", func() { gm[fmt.Sprint(i(1))+string(st(1))] = vs(pair(i(2))) })
	do("22", func() { t.get(1).m[string(st(1))] = vs(pair(i(2))) })
	do("23", func() { gm[string(append(st(1), st(2)...))] = vs(pair(i(2))) })
	do("24", func() { gm[string(st(1)[:i(1)])] = vs(pair(i(2))) })
	do("25", func() { gm[string([]byte{byte(i(65)), 'q'})] = vs(pair(i(2))) })
	do("26", func() { gm[string(st(1))] = gm[string(st(2))] + vs(pair(i(2))) })
	do("27", func() { y, gm[string(append([]byte("q"), st(1)[:0]...))] = pair(vs(pair(i(2)))) })
	do("28", func() { gm[string(st(1))] = len(string(st(2))) + i(vs(pair(i(2)))) })
	do("29", func() { b = []byte("bz"); gm[string(st(1))] |= wr(b) + vs(pair(i(2))) })
	do("30", func() {
		for gm[string(st(1))] = vs(pair(i(2))); x < 0; x++ {
		}
	})
	do("31", func() { b = []byte("bz"); gm[string(b)], gm["x"] = wr(b), i(4) })
	do("32", func() { b = []byte("bz"); gm[string(b)], x = pair(wr(b)) })
	fmt.Println(x, y, ok, a, km, am, bm)
}
