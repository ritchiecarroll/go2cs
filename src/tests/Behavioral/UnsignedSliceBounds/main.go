// A slice bound held in a uint, a uint64 or a uintptr is checked at its full value, and Go's panic names it as the number
// it is: `slice bounds out of range [:9223372036854775813] with capacity 3`. Every kind of value a slice is taken of, with
// the bound at each of the three places, and the same forms with a bound that is in range.
package main

import (
	"fmt"
	"unsafe"
)

type idx uint64
type off int64

func try(what string, f func()) {
	defer func() { fmt.Println(what, recover()) }()
	f()
}

func gen[T ~uint64 | ~int](s []int, h T) []int { return s[:h] }

type names []int
type grid [4]int
type text string
type board grid

type rec struct {
	n int
	b [4]byte
}

func seq[S ~[]byte | ~string, T uint64 | uintptr](s S, lo, hi T) int { return len(s[lo:hi]) }

func arr[E any, S ~[]E](s S, hi uint64) S { return s[:hi] }

func arr3[E any, S ~[]E](s S, lo uintptr, max uint64) S { return s[lo:2:max] }

func arrOf[E any, S ~[]E](s S, lo idx, hi off) []S { return []S{s[lo:], s[:hi], s[lo:hi], s[lo:2:hi]} }

func arrInt[E any, S ~[]E, N ~int64 | ~uint64](s S, a int64, b uint32, c N) []S {
	return []S{s[a:], s[:b], s[c:]}
}

func ptr[P ~*[3]int](p P, hi uint) []int { return p[:hi] }

func main() {
	var h uint64 = 1<<63 + 5
	var g uint64 = 1<<32 + 1
	var u uint = 1<<63 + 5
	var p uintptr = 1<<63 + 7
	var i idx = 1<<63 + 5
	var n int64 = -3 // the bounds below 0 come from it: Go on arm64 names a constant one by a wrong number
	var i8 int8 = -1
	s := make([]int, 3)
	a := [4]int{}
	pa := &a
	str := "abc"
	try("s[:h]", func() { _ = s[:h] })
	try("s[h:]", func() { _ = s[h:] })
	try("s[h:h]", func() { _ = s[h:h] })
	try("s[0:1:h]", func() { _ = s[0:1:h] })
	try("s[0:h:h]", func() { _ = s[0:h:h] })
	try("s[h:1:2]", func() { _ = s[h:1:2] })
	try("s[0:h:2]", func() { _ = s[0:h:2] })
	try("s[:g]", func() { _ = s[:g] })
	try("s[g:]", func() { _ = s[g:] })
	try("s[:u]", func() { _ = s[:u] })
	try("s[:p]", func() { _ = s[:p] })
	try("s[:i]", func() { _ = s[:i] })
	try("s[n:]", func() { _ = s[n:] })
	try("s[:i8]", func() { _ = s[:i8] })
	try("a[:h]", func() { _ = a[:h] })
	try("a[h:]", func() { _ = a[h:] })
	try("a[0:1:h]", func() { _ = a[0:1:h] })
	try("pa[:h]", func() { _ = pa[:h] })
	try("pa[h:]", func() { _ = pa[h:] })
	try("str[:h]", func() { _ = str[:h] })
	try("str[h:]", func() { _ = str[h:] })
	try(`"abc"[h:]`, func() { _ = "abc"[h:] })
	try("str[g:]", func() { _ = str[g:] })
	try("gen", func() { _ = gen(s, h) })
	try("ok", func() { fmt.Println(s[uint64(1):uint8(2)], str[uint32(1):], a[:uint16(2)]) })
	nn, g4, tx, vw := names{1, 2, 3}, grid{1, 2, 3, 4}, text("hello"), board{5, 6, 7, 8}
	pg := &g4
	nn3 := nn[:2:uint64(3)]
	fmt.Printf("%T %v %d\n", nn3, nn3, cap(nn3))
	try("named slice", func() { _ = nn[:h] })
	try("named slice 3", func() { _ = nn[1:2:h] })
	try("named slice lo", func() { _ = nn[u:] })
	try("named array", func() { _ = g4[:u] })
	try("named array 3", func() { _ = g4[p:1:2] })
	try("named array pointer", func() { _ = pg[h:] })
	try("named string", func() { _ = tx[:h] })
	try("named string lo", func() { _ = tx[h:] })
	try("board", func() { _ = vw[h:h] })
	try("seq bytes", func() { _ = seq([]byte("abc"), 0, h) })
	try("seq bytes lo", func() { _ = seq([]byte("abc"), h, 2) })
	try("seq string", func() { _ = seq("abc", p, p) })
	try("seq ok", func() { fmt.Println(seq("abcd", uint64(1), 3)) })
	try("arr", func() { _ = arr(nn, h) })
	try("arr ok", func() { x := arr(nn, 2); x[0] = 9; fmt.Printf("%T %v %v\n", x, x, nn) })
	try("arr lo", func() { _ = arr3(nn, p, 3) })
	try("arr max", func() { _ = arr3(nn, 1, h) })
	try("arr3 ok", func() { x := arr3(nn, 1, 2); fmt.Println(x, cap(x)) })
	try("arr defined", func() { fmt.Println(arrOf(nn, 1, 3)) })
	try("arr defined lo", func() { arrOf(nn, i, 3) })
	try("arr defined hi", func() { arrOf(nn, 1, off(n)) })
	try("arr integers", func() { fmt.Println(arrInt(nn, 1, 2, idx(3)), arrInt(nn, 0, 0, off(0))) })
	try("arr integer lo", func() { arrInt(nn, n, 2, i) })
	try("arr of a type parameter", func() { arrInt(nn, 1, 2, i) })
	try("arr of a signed type parameter", func() { arrInt(nn, 1, 2, off(n)-4) })
	try("gen int", func() { _ = gen(s, int(n)-1) })
	try("gen idx", func() { _ = gen(s, i) })
	three := [3]int{1, 2, 3}
	try("ptr", func() { _ = ptr(&three, u) })
	up := unsafe.Pointer(&three)
	try("view 2", func() { _ = (*[3]int)(up)[:h] })
	try("view 3", func() { _ = (*[3]int)(up)[0:1:h] })
	try("view lo", func() { _ = (*[3]int)(up)[h:] })
	try("view ok", func() { x := (*[3]int)(up)[p-1<<63-6:]; x[0]++; fmt.Println(three) })
	try("element", func() { _ = (*[3]int)(up)[h] })
	try("element address", func() { _ = &(*[3]int)(up)[p] })
	try("element ok", func() { fmt.Println((*[3]int)(up)[u-1<<63-4]) })
	try("copy to view", func() { copy((*[3]int)(up)[h:], s) })
	try("copy from view", func() { copy(s, (*[3]int)(up)[p:]) })
	var r rec
	try("inline", func() { copy(r.b[h:], "xy") })
	try("inline 2", func() { copy(r.b[1:u], []byte("xy")) })
	try("inline ok", func() { fmt.Println(copy(r.b[uint64(1):u-1<<63-2], []byte("xyz")), r.b) })
	try("bytes of literal", func() { _ = []byte("abc")[:h] })
	try("mixed", func() {
		var b uint8 = 1
		var w uint32 = 2
		fmt.Println(s[b:w:u-1<<63-2], s[b:i-1<<63-3], s[n+3:u-1<<63-4])
	})
	try("minus", func() { _ = s[:uint64(len(s))-4] })
	defer func() { fmt.Println(recover().(error).Error()) }()
	_ = str[1:k()]
}

func k() uint64 { return 1<<64 - 1 }
