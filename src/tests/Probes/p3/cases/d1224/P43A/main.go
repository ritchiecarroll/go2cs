// A deferred or spawned call whose receiver or function value holds a call or is changed by a call of its arguments,
// beside a call over a spread call; and stores into a map keyed by bytes.
package main

import (
	"fmt"
	"strings"
)

var out []string

var done = make(chan bool)

func note(parts ...any) { out = append(out, fmt.Sprint(parts...)) }

func flush(tag any) {
	fmt.Println(tag, strings.Join(out, " | "))
	out = nil
}

type box struct {
	n  int
	fn func(int)
}

type gbox[T any] struct{ v T }

type shower interface{ show(int) }

func (b box) show(n int)       { note("show ", b.n, " ", n) }
func (b *box) pshow(n int)     { note("pshow ", b.n, " ", n) }
func (b box) goShow(n int)     { b.show(n); done <- true }
func (g gbox[T]) show(n int)   { note("gshow ", g.v, " ", n) }
func (b box) next(n int) box   { note("next ", b.n); return box{n: n} }

var shared = box{n: 1}
var list = []box{{n: 10}, {n: 20}}
var byKey = map[string]box{"a": {n: 30}}

func mk(n int) box         { note("mk ", n); return box{n: n, fn: func(k int) { note("fn ", n, " ", k) }} }
func pmk(n int) *box       { note("pmk ", n); return &box{n: n} }
func gmk[T any](v T) gbox[T] { note("gmk ", v); return gbox[T]{v} }
func imk(n int) shower     { note("imk ", n); return box{n: n} }
func key(s string) string  { note("key ", s); return s }
func idx(i int) int        { note("idx ", i); return i }
func bytesOf(s string) []byte { note("bytes ", s); return []byte(s) }

func pair(n int) (int, int) {
	note("pair ", n)
	shared.n += 100
	list[1].n++
	return n, n + 1
}

func sum(x ...int) int { return len(x)*100 + x[0] }

func run(tag any, f func()) {
	shared, list = box{n: 1}, []box{{n: 10}, {n: 20}}
	f()
	flush(tag)
}

func main() {
	// 1: receivers that hold a call
	run(1, func() {
		defer mk(1).show(sum(pair(2)))
		defer pmk(3).pshow(sum(pair(4)))
		defer gmk("g").show(sum(pair(5)))
		defer imk(6).show(sum(pair(7)))
		defer mk(8).next(9).show(sum(pair(10)))
	})

	// 2: receivers that hold no call and are changed by the call of the arguments
	run(2, func() {
		defer shared.show(sum(pair(1)))
		defer list[1].show(sum(pair(2)))
		p := &shared
		defer p.pshow(sum(pair(3)))
		b := box{n: 5}
		defer b.show(sum(pair(4)) + func() int { b.n = 6; return 0 }())
	})

	// 3: indexed and keyed receivers, a method expression, a method value, a field of func type
	run(3, func() {
		defer list[idx(1)].show(sum(pair(1)))
		defer byKey[key("a")].show(sum(pair(2)))
		defer box.show(mk(3), sum(pair(4)))
		f := mk(5).show
		defer f(sum(pair(6)))
		defer mk(7).fn(sum(pair(8)))
		defer (*box).pshow(pmk(9), sum(pair(10)))
	})

	// 4: the go statement
	run(4, func() {
		go mk(1).goShow(sum(pair(2)))
		<-done
		go shared.goShow(sum(pair(3)))
		<-done
		go list[idx(0)].goShow(sum(pair(4)) + idx(5))
		<-done
	})

	// 5: the call's own spread, and plain functions
	run(5, func() {
		two := func(a, b int) { note("two ", a, " ", b) }
		defer two(pair(1))
		defer func(a, b int) { note("lit ", a, " ", b) }(pair(idx(2)))
		defer note(sum(pair(3)), " ", idx(4))
		defer mk(5).fn(sum(pair(sum(pair(6)))))
	})

	// 6: stores into a map keyed by a string of bytes that a call makes
	m, x := map[string]int{}, 0
	m[string(bytesOf("a"))] = sum(pair(1))
	m[string(bytesOf("b"))], x = idx(2), sum(pair(3))
	m[string(bytesOf("c"))] += sum(pair(4))
	m[string(bytesOf("a"))]++
	m[key("d")] = sum(pair(5))
	x, m[string(bytesOf("e"))] = pair(sum(pair(6)))
	flush(fmt.Sprint(6, " ", m, " ", x))
}
