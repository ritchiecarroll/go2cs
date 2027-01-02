// TypeParamWideIndex: a value whose type is a type parameter over slices, arrays or strings, indexed and sliced by every
// integer kind, and a slice or map of such a type put where its core type `[]E` or `map[K]V` is declared: a field, an
// element, a send. The index keeps its full value, so one past the end panics with Go's text, and the slice that lands in
// the field shares its backing with the one it came from.
package main

import (
	"fmt"
	"strings"
)

type i64 int64
type u32 uint32
type u64 uint64
type uptr uintptr
type small int8
type word uint

type names []string
type bytes []byte
type text string
type triple [3]int
type counts map[string]int

func every[S ~[]E, E any](s S, a int64, b uint, c uint32, d uintptr, e uint64, f i64, g u32, h uptr, j small, k word, l u64, m int32, n uint8, o uint16) []E {
	return []E{s[a], s[b], s[c], s[d], s[e], s[f], s[g], s[h], s[j], s[k], s[l], s[m], s[n], s[o], s[0], s[len(s)-1]}
}

func store[S ~[]E, E any](s S, e E, a int64, b uint, c uint32, d uintptr, f i64, g uptr, h uint64) {
	s[a] = e
	s[b] = e
	s[c] = e
	s[d] = e
	s[f] = e
	s[g] = e
	s[h] = e
}

func windows[S ~[]E, E any](s S, a int64, b uint, c uint32, d uintptr, f i64, g uptr, h uint64, k word) {
	fmt.Println(s[a:], s[:b], s[1:c], s[d:], s[:f], s[g:], s[:h:3], s[0:b:h], s[k:], s[a:h])
}

func update[S ~[]E, E ~int](s S, i uint64, j int64) {
	s[i] += 2
	s[i]++
	s[j]--
	s[i], s[j] = s[j], s[i]
}

func address[S ~[]E, E any](s S, i uint64, j int64) (*E, *E) {
	return &s[i], &s[j]
}

func byKind[S ~[]E, E any, I ~int64 | ~uint8 | ~uint64](s S, i I) (E, S) {
	return s[i], s[i:]
}

func fixed[A ~[3]E, E any](a A, i uint64, j int64) (E, E) {
	a[i] = a[j]

	return a[i], a[0]
}

func behind[A ~[3]int](a *A, i uint64, j int64) int {
	(*a)[i] += (*a)[j]

	return (*a)[i]
}

func either[T ~string | ~[]byte](s T, a int64, b uint, c uint32, d uintptr, e uint64, f i64, g uptr) {
	fmt.Println(s[a], s[b], s[c], s[d], s[e], s[f], s[g], len(s[a:]), len(s[:b]), len(s[c:d]), len(s[e:]), len(s[f:g]))
}

func letters[T ~string](s T, i uint64, j int64) (byte, byte, T) {
	return s[i], s[j], s[i:]
}

func octets[T ~[]byte](s T, i uint64, j int64) (byte, byte, T) {
	return s[i], s[j], s[j:i]
}

func nested[S ~[]E, E any](s []S, i, j uint64, k int64) (E, E) {
	return s[i][j], s[k][k]
}

func keyed[M ~map[uint64]V, V any](m M, i uint64) V {
	return m[i]
}

func caught(what string, f func()) {
	defer func() { fmt.Println(what, recover()) }()
	f()
}

// caughtConst leaves the number out: Go on arm64 names a constant index past 31 by a wrong one.
func caughtConst(what string, f func()) {
	defer func() {
		text, _, _ := strings.Cut(fmt.Sprint(recover()), " [")
		fmt.Println(what, text)
	}()
	f()
}

var wide = uint64(1) << 40

func past[S ~[]E, E any](s S) {
	u, i := uint64(1)<<63+5, int64(-1)
	caught("uint64", func() { _ = s[u] })
	caught("uint64 low bits", func() { _ = s[wide] })
	caughtConst("uint64 constant", func() { _ = s[uint64(1)<<32] })
	caught("int64", func() { _ = s[i] })
	caught("int64 low bits", func() { _ = s[int64(wide)] })
	caughtConst("int64 constant", func() { _ = s[int64(1)<<40] })
	caught("store", func() { var zero E; s[u] = zero })
	caught("address", func() { _ = &s[u] })
	caught("low", func() { _ = s[wide:] })
	caught("high", func() { _ = s[:wide] })
	caughtConst("low constant", func() { _ = s[uint64(1)<<40:] })
	caughtConst("high constant", func() { _ = s[:uint64(1)<<40] })
	caught("max", func() { _ = s[0:1:uint32(7)] })
}

func pastText[T ~string | ~[]byte](s T) {
	u, i := uint64(1)<<63+5, int64(-1)
	caught("text uint64", func() { _ = s[u] })
	caught("text int64", func() { _ = s[i] })
	caught("text low", func() { _ = s[wide:] })
	caughtConst("text low constant", func() { _ = s[uint64(1)<<40:] })
}

func pastArray[A ~[3]E, E any](a A) {
	u, i := uint64(1)<<63+5, int64(-1)
	caught("array uint64", func() { _ = a[u] })
	caught("array int64", func() { _ = a[i] })
}

type box[E any] struct{ v []E }

type pair[S ~[]E, E any] struct {
	slice S
	v     []E
}

type table[K comparable, V any] struct{ m map[K]V }

func boxed[S ~[]E, E any](s S) (box[E], *box[E], pair[S, E]) {
	return box[E]{v: s}, &box[E]{s}, pair[S, E]{slice: s, v: s[1:]}
}

func collected[S ~[]E, E any](s S) ([][]E, map[int][]E, [2][]E, []*box[E]) {
	return [][]E{s, s[1:], nil}, map[int][]E{1: s}, [2][]E{1: s}, []*box[E]{{s}, {v: s}}
}

func keep[S ~[]E, E any](s S) box[E] {
	return box[E]{s}
}

func unnamed[S ~[]E, E any](s S) []E {
	x := struct{ a, b []E }{s, s[1:]}

	return x.b
}

func sent[S ~[]E, E any](s S) []E {
	c := make(chan []E, 2)
	c <- s

	select {
	case c <- s[1:]:
	default:
	}

	<-c

	return <-c
}

func joined[S ~[]E, E any](ss ...S) (r [][]E) {
	for _, s := range ss {
		r = append(r, [][]E{s, s[:1]}...)
	}

	return r
}

func tabled[M ~map[K]V, K comparable, V any](m M) (table[K, V], []map[K]V) {
	return table[K, V]{m}, []map[K]V{m}
}

func main() {
	seven := []int{10, 11, 12, 13, 14, 15, 16}
	fmt.Println(every(seven, 1, 2, 3, 4, 5, 6, 5, 4, 3, 2, 1, 0, 1, 2))
	fmt.Println(every(names{"a", "b"}, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0))
	store(seven, 9, 0, 1, 2, 3, 4, 5, 6)
	fmt.Println(seven)
	windows([]int{1, 2, 3, 4, 5, 6, 7}, 1, 2, 3, 1, 2, 3, 3, 1)

	three := []int{1, 2, 3}
	update(three, 2, 0)
	fmt.Println(three)

	p, q := address(three, 2, 1)
	*p, *q = 8, 7
	fmt.Println(three)

	first, rest := byKind(names{"a", "b", "c"}, uint8(1))
	fmt.Printf("%v %T %v\n", first, rest, rest)
	fmt.Println(byKind(three, int64(2)))
	fmt.Println(byKind(three, uint64(0)))

	fmt.Println(fixed([3]int{1, 2, 3}, 2, 1))
	fmt.Println(fixed([3]string{"x", "y", "z"}, 0, 2))
	array := triple{1, 2, 3}
	fmt.Println(behind(&array, 2, 0), array)

	either("abcdef", 1, 2, 3, 4, 5, 1, 2)
	either(text("abcdef"), 1, 2, 3, 4, 5, 1, 2)
	either([]byte("abcdef"), 1, 2, 3, 4, 5, 1, 2)
	either(bytes("abcdef"), 1, 2, 3, 4, 5, 1, 2)
	fmt.Println(letters(text("abc"), 1, 2))
	fmt.Println(octets(bytes("abc"), 2, 1))
	fmt.Println(nested([][]int{{1}, {2, 3}}, 1, 0, 1))
	fmt.Println(keyed(map[uint64]string{3: "three"}, 3))

	past([]int{1})
	past(names{"a"})
	pastText("a")
	pastText(bytes("a"))
	pastArray([3]int{})
	pastArray(triple{})

	list := names{"a", "b"}
	a, b, c := boxed(list)
	a.v[0] = "A"
	c.v[0] = "B"
	fmt.Printf("%v %v %v %v %T %T\n", list, a, *b, c, a.v, c.slice)

	d, e, f, g := collected(list)
	d[0][0] = "D"
	e[1][1] = "E"
	fmt.Println(list, d, e, f, *g[0], *g[1], d[2] == nil)
	fmt.Println(unnamed(list), sent(list), joined(list, list[1:]))

	m := counts{"a": 1}
	t, ms := tabled(m)
	t.m["b"] = 2
	ms[0]["c"] = 3
	fmt.Printf("%v %v %T %T\n", m, len(ms[0]), t.m, ms[0])

	none, _ := tabled(counts(nil))
	fmt.Println(none.m == nil, keep(names(nil)).v == nil, keep(names{}).v == nil)

	indexes()
}
