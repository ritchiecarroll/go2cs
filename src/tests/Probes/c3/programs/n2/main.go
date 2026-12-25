package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type hdr struct {
	a [4]int
	m [2][5]int
	n int
	q *hdr
	s []int
}
type ct int
type rec struct {
	N int
	A any
	C ct
}

func (h *hdr) size() int     { return len(h.a) }
func (h *hdr) idx(i int) int { return i % len(h.a) }
func (h hdr) val() int       { return len(h.a) }

var gh *hdr
var glen = len(gh.a)
var gany any = len(gh.a)
var glit = func() int { return len(gh.m[1]) }

const cl = len(gh.a)
const cl64 int64 = int64(len(gh.a)) << 40

var gs = []int{len(gh.a), cl}

func sum(xs ...int) (s int) {
	for _, x := range xs {
		s += x
	}
	return s
}
func named(h *hdr) (n int, err error) { n = len(h.a); return n, errors.New("e") }
func bare(h *hdr) (n int) {
	defer func() { n <<= 40 }()
	return len(h.a)
}
func guard(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

// Reads that do not always run.
func maybeSwitch(h *hdr, k int) int {
	switch {
	case k > 0 && h.n > 0:
		return 1
	case k > 1:
		_ = h.n
	}
	return len(h.a)
}
func maybeOr(h *hdr, k int) int {
	if k == 0 || h.n > 0 {
		return len(h.a)
	}
	return -1
}
func maybeAnd(h *hdr) int {
	if h != nil && h.n > 0 || len(h.a) == 4 {
		return len(h.a) + 1
	}
	return -1
}
func maybeFor(h *hdr, k int) (r int) {
	for i := 0; i < k; i++ {
		r += h.n
	}
	for range k {
		r += h.n
	}
	return r + len(h.a)
}
func maybeLit(h *hdr) int {
	f := func() int { return h.n }
	_ = f
	g := &h.a
	_ = g
	return len(h.a)
}
func maybeIfElse(h *hdr, k int) int {
	if k > 0 {
		fmt.Print(h.n)
	} else if k < 0 && h.n == 1 {
		return 0
	}
	return len(h.a)
}
func addr(h *hdr) int {
	p := &h.n
	_ = p
	return len(h.a)
}
func addrOf(h *hdr) int {
	x := h.n
	set(&h)
	return x + len(h.a)
}
func set(p **hdr) { *p = nil }
func reassign(h *hdr) int {
	x := h.n
	h = h.q
	return x + len(h.a)
}
func inClosureReassign(h *hdr) int {
	x := h.n
	func() { h = nil }()
	return x + len(h.a)
}
func loopReassign(h *hdr) (r int) {
	for h != nil {
		r += h.n + len(h.a)
		h = h.q
	}
	return r + len(h.a)
}
func deferred(h *hdr) (r int) {
	defer func() {
		recover()
		r = len(h.a)
	}()
	return h.n
}
func methodRead(h *hdr) int {
	_ = h.size()
	return len(h.a)
}
func tswitch(x any) int {
	switch h := x.(type) {
	case *hdr:
		return len(h.a)
	case **hdr:
		return len((*h).a)
	}
	return 0
}
func ordered(h *hdr) int { return len(h.a) + h.n }
func qread(h *hdr) int   { _ = h.n; return len(h.q.a) }
func sizeofRead(h *hdr) int {
	x := len(h.a) * 2
	return x + len(h.m)
}
func selectRead(h *hdr, c chan int) int {
	select {
	case <-c:
		_ = h.n
	default:
	}
	return len(h.a)
}
func labelled(h *hdr, k int) int {
	i := 0
again:
	if i > k {
		return len(h.a)
	}
	i++
	goto again
}

func main() {
	var h *hdr
	full := &hdr{n: 1}
	fmt.Println(glen, gany, glit(), cl, cl64, gs, h.size(), h.idx(7), full.val())
	fmt.Printf("%T %T %T\n", glen, gany, cl)
	v := len(h.a)
	v <<= 40
	w := len(h.a) - 1
	w <<= 40
	fmt.Println(v, w)
	for i := len(h.a) - 1; i >= 0; i-- {
		fmt.Print(i<<33, " ")
	}
	for i := 0; i < len(h.a); i++ {
		fmt.Print(i, " ")
	}
	for i, j := 0, len(h.a); i < j; i, j = i+1, j-1 {
		fmt.Printf("%T ", j)
	}
	fmt.Println()
	r := rec{len(h.a), len(h.a), ct(len(h.a))}
	r2 := rec{N: len(h.a), A: len(h.m) - 1, C: ct(len(h.a)) << 33}
	fmt.Printf("%v %T %v %T\n", r, r.A, r2, r2.A)
	var p = new(int)
	*p = len(h.a)
	*p += len(h.m)
	full.n = len(h.a) * len(h.m)
	fmt.Println(*p, full.n, sum(len(h.a), len(h.m)), sum(), 1<<len(h.a), *p<<len(h.a), uint(len(h.a))<<40, uint8(1)<<len(h.a))
	fmt.Println(strings.Repeat("x", len(h.a)), time.Duration(len(h.a))*time.Second, len(h.a)/3, len(h.a)%3, -len(h.a)/3, float64(len(h.a)-1)/2, len(h.a)&1|2)
	ch := make(chan int, len(h.a))
	ch <- len(h.a)
	fmt.Println(<-ch, cap(ch), min(len(h.a), 10), min(*p, len(h.a)), append([]int{1}, len(h.a)), append([]any{1}, len(h.a)))
	switch *p {
	case len(h.a), len(h.a) + 2:
		fmt.Println("six")
	}
	switch len(h.a) {
	case 4:
		fmt.Println("tag")
	}
	switch x := len(h.a); {
	case x<<40 > 1:
		fmt.Printf("%T %v\n", x, x<<40)
	}
	var arr [len(h.a)]string
	fmt.Println(len(arr), arr[len(h.a)-1] == "", len(h.a) == len(h.m), len(h.a) != 4)
	m := map[string]int{"a": len(h.a)}
	m["b"] = len(h.a)
	m["a"] += len(h.a)
	mi := map[int]int{}
	mi[len(h.a)]++
	ma := map[any]int{}
	ma[len(h.a)]++
	fmt.Println(m, mi, ma[4])
	var i64 int64 = int64(len(h.a) - 1)
	var i8 = int8(len(h.a))
	var fn func(int) any = func(x int) any { return x }
	fn2 := func(xs ...any) any { return xs[0] }
	fmt.Printf("%v %v %T %T\n", i64, i8, fn(len(h.a)), fn2(len(h.a)-1))
	func() { defer fmt.Printf("%T %v\n", len(h.a), len(h.a)); defer fn(len(h.a)) }()
	done := make(chan any)
	go func(x any) { done <- x }(len(h.a))
	fmt.Printf("%T\n", <-done)
	n, err := named(h)
	fmt.Println(n, err, bare(h))
	var a, b, c = len(h.a), 2, any(len(h.a))
	a, b = b, len(h.a)
	b <<= 40
	fmt.Printf("%v %v %T\n", a, b, c)

	guard("maybeSwitch", func() { fmt.Println(maybeSwitch(nil, 0)) })
	guard("maybeSwitch2", func() { fmt.Println(maybeSwitch(nil, 2)) })
	guard("maybeOr", func() { fmt.Println(maybeOr(nil, 0)) })
	guard("maybeAnd", func() { fmt.Println(maybeAnd(nil), maybeAnd(full)) })
	guard("maybeFor", func() { fmt.Println(maybeFor(nil, 0)) })
	guard("maybeFor1", func() { fmt.Println(maybeFor(nil, 1)) })
	guard("maybeLit", func() { fmt.Println(maybeLit(full)) })
	guard("maybeIfElse", func() { fmt.Println(maybeIfElse(nil, 0)) })
	guard("maybeIfElse", func() { fmt.Println(maybeIfElse(nil, -1)) })
	guard("addr", func() { fmt.Println(addr(full)) })
	guard("addrOf", func() { fmt.Println(addrOf(full)) })
	guard("reassign", func() { fmt.Println(reassign(full)) })
	guard("closureReassign", func() { fmt.Println(inClosureReassign(full)) })
	guard("loopReassign", func() { fmt.Println(loopReassign(&hdr{q: full})) })
	guard("deferred", func() { fmt.Println(deferred(nil)) })
	guard("methodRead", func() { fmt.Println(methodRead(nil)) })
	guard("tswitch", func() { fmt.Println(tswitch(h), tswitch(&h)) })
	guard("ordered", func() { fmt.Println(ordered(full)) })
	guard("orderedNil", func() { fmt.Println(ordered(nil)) })
	guard("qread", func() { fmt.Println(qread(full)) })
	guard("sizeofRead", func() { fmt.Println(sizeofRead(nil)) })
	guard("selectRead", func() { fmt.Println(selectRead(nil, nil)) })
	guard("labelled", func() { fmt.Println(labelled(nil, 2)) })
	guard("val", func() { fmt.Println(h.val()) })
}
