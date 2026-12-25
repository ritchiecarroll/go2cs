package main

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
)

type grid [2]int
type board grid

type key [4]byte
type id key

type summer interface{ sum() int }

func (g grid) sum() int    { return g[0] + g[1] }
func (b board) sum() int   { return b[0] * b[1] }
func (b *board) set(v int) { b[0] = v }

func one[T any](v T) string                      { return fmt.Sprintf("%T", v) }
func same[T comparable](a, b T) bool             { return a == b }
func elems[A ~[2]E, E any](a A) E                { return a[1] }
func pick[K comparable, V any](m map[K]V, k K) V { return m[k] }
func any2(v any) string {
	switch t := v.(type) {
	case grid:
		return "grid " + fmt.Sprint(t.sum())
	case board:
		return "board " + fmt.Sprint(t.sum())
	case [2]int:
		return "array"
	}
	return "none"
}

type box struct {
	b board
	i id
}

func main() {
	b := board{3, 4}
	g := grid(b)
	fmt.Println(len(b), cap(b), b == board{3, 4}, b != board(g), any(b) == any(g), any(b) == any(board{3, 4}))
	m := map[board]string{{3, 4}: "x", board(grid{1, 1}): "y"}
	m[b] += "z"
	_, ok := m[board{9, 9}]
	delete(m, board{1, 1})
	fmt.Println(m, ok, len(m), pick(m, b), pick(map[id]int{{1}: 5}, id{1}))
	fmt.Println(one(b), one(g), one([2]int(b)), same(b, board{3, 4}), elems(b), elems(g), any2(b), any2(g), any2([2]int(b)))
	s := b[:]
	s = append(s, b[1:]...)
	n := copy(b[:], s[1:])
	fmt.Println(s, n, b, slices.Max(b[:]), slices.Index(b[:], 4))
	for i, v := range b {
		fmt.Print(i, v, " ")
	}
	for i := range &b {
		b[i]++
	}
	p := &b
	p.set(8)
	(*p)[1] += 2
	e := &b[1]
	*e *= 2
	var sm summer = b
	fmt.Println(b, len(p), sm.sum(), *p == b, p[1])
	k := id{1, 2, 3, 4}
	fmt.Println(string(k[:]) == "\x01\x02\x03\x04", k, fmt.Sprintf("%x %v %s", k, key(k), []byte(k[:1])), [4]byte(k) == [4]byte{1, 2, 3, 4})
	x, y := box{b, k}, box{b: b, i: k}
	x.b[0] = 1
	fmt.Println(x == y, x, reflect.DeepEqual(x, y), reflect.TypeOf(b).Kind(), reflect.ValueOf(b).Len())
	bs := []board{{2, 1}, b, {1, 5}}
	sort.Slice(bs, func(i, j int) bool { return bs[i][0] < bs[j][0] })
	ch := make(chan board, 1)
	ch <- b
	c := <-ch
	b, c = c, board{0, 1}
	f := func(vs ...board) int { return len(vs) }
	fmt.Println(bs, slices.Contains(bs, board{1, 5}), b, c, f(b, c), min(b[0], c[0]))
	clear(b[:])
	var z board
	fmt.Println(b == z, z)
	defer func(v board) { fmt.Println("deferred", v, recover()) }(c)
	panic(b)
}
