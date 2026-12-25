// Review probe: assignment targets written in parentheses, in the statement forms that take a target.
package main

import (
	"errors"
	"fmt"
)

type T struct {
	n   int
	arr [3]int
	p   *T
	s   []int
	m   map[string]int
}

type Shape interface{ Area() int }
type sq int

func (s sq) Area() int { return int(s * s) }

var global = 1
var pkgArr [3]int
var calls []string

func idx(name string, i int) int { calls = append(calls, name); return i }
func val(name string, v int) int { calls = append(calls, name); return v }
func two() (int, string)         { return 7, "seven" }
func boom(a []int) int           { return a[9] }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func named() (res int) {
	defer func() { (res) *= 2 }()
	(res) = 5
	return
}

func swap(a, b *int) { (*a), (*b) = (*b), (*a) }

func main() {
	x, y := 1, 2
	p := &x
	(*p), y = y, (*p)
	fmt.Println("01", x, y)
	swap(&x, &y)
	(x), (y) = (y), (x)
	fmt.Println("02", x, y)
	a := []int{1, 2, 3}
	(a[0]), (a[2]) = a[2], a[0]
	(a)[1], x = x, (a)[1]
	fmt.Println("03", a, x)
	s, t := T{n: 1}, &T{n: 2}
	(s.n), (t.n) = t.n, s.n
	(s).arr[0], (t).arr[1] = 4, 5
	((s).arr)[2] = 6
	(*t).arr[2] = 7
	(t.arr)[0]++
	fmt.Println("04", s.n, t.n, s.arr, t.arr)
	try("05", func() { (*p), y = 50, boom(a) })
	try("05", func() { (a[0]), (a[1]) = 60, boom(a) })
	fmt.Println("05", x, y, a)
	(x)++
	(a[1])--
	(*p) += 10
	(s.n) <<= 3
	(pkgArr[idx("g", 1)]) += 4
	(global) |= 6
	fmt.Println("06", x, a, s.n, pkgArr, global)
	m := map[string]int{"a": 1}
	(m["a"])++
	(m["b"]) = 5
	(m["a"]), (m["c"]) = m["b"], m["a"]
	text := map[int]string{}
	(text[1]) += "x"
	(text[1]) += "y"
	fmt.Println("07", m, text)
	var i, v int
	for (i), (v) = range a {
	}
	fmt.Println("08", i, v)
	for (a[0]), (*p) = range []int{7, 8, 9} {
	}
	for (s.n) = range 4 {
	}
	var k string
	for (k) = range map[string]int{"only": 1} {
	}
	fmt.Println("09", a, x, s.n, k)
	ch := make(chan int, 2)
	ch <- 11
	ch <- 12
	var ok bool
	select {
	case (v), (ok) = <-ch:
	}
	select {
	case (a[2]) = <-ch:
	}
	close(ch)
	(i), (ok) = <-ch
	fmt.Println("10", v, a, i, ok)
	var word string
	(x), (word) = two()
	(v), (ok) = m["zz"]
	var sh Shape = sq(3)
	var q sq
	(q), (ok) = sh.(sq)
	(_), (word) = two()
	(_) = x
	fmt.Println("11", x, word, v, ok, q)
	((x)) = 21
	(*(p)) += 1
	(*(&y)) = 23
	arr := [3]int{}
	pa := &arr
	(*pa)[1] = 24
	(pa)[2] = 25
	pp := &p
	*(*pp) += 100
	(**pp)++
	fmt.Println("12", x, y, arr)
	t.p = &T{}
	(t.p).n = 31
	(*(t.p)).arr[0] = 32
	(*t.p) = T{n: 33}
	((t).p).s = []int{1}
	(t.p.s)[0] = 34
	t.p.m = map[string]int{}
	(t.p.m)["k"] = 35
	fmt.Println("13", t.p.n, t.p.arr, t.p.s, t.p.m)
	other := [3]int{9, 9, 9}
	(arr) = other
	other[0] = 1
	grid := [][2]T{{{n: 1}, {n: 2}}}
	(grid[0][1]) = s
	(grid)[0][0], (grid[0])[1] = grid[0][1], grid[0][0]
	fmt.Println("14", arr, grid[0][0].n, grid[0][1].n)
	(sh) = sq(4)
	var err error
	(err) = errors.New("e")
	fmt.Println("15", sh.Area(), err)
	count := 0
	inc := func() { (count)++; (*p) = count }
	inc()
	inc()
	fmt.Println("16", count, x, named())
	calls = nil
	b := []int{0, 0, 0}
	(a[idx("i1", 0)]), (b[idx("i2", 1)]) = val("v1", 1), val("v2", 2)
	fmt.Println("17", calls, a, b)
	for (i) = 0; i < 3; (i)++ {
		(b[i]) += i
	}
	lit := struct{ f, g int }{}
	(lit.f), (lit.g) = 1, 2
	(lit).f, (lit).g = lit.g, lit.f
	fmt.Println("18", b, lit)
	str := "ab"
	(str) += "c"
	bs := []byte("xyz")
	(bs[0]), (bs[2]) = bs[2], bs[0]
	var e any
	(e) = 5
	(e), (ok) = sh.(Shape)
	fmt.Println("19", str, string(bs), e, ok)
}
