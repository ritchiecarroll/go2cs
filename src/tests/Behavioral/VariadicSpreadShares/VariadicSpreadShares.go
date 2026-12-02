// A variadic function called with a spread, f(s...), receives the caller's slice itself: every
// write, append within capacity, copy and kept or captured reference reaches s, and cap reads s's
// capacity. Only a pack of loose arguments, f(a, b), is private to the callee.
package main

import "fmt"

var kept []int

func keep(xs ...int)           { kept = xs }
func ret(xs ...int) []int      { return xs }
func capture(xs ...int) func() { return func() { xs[0] = 100 } }
func appendIn(xs ...int)       { xs = append(xs[:1], 200) }
func copyIn(xs ...int)         { copy(xs, []int{300, 301}) }
func write(xs ...int)          { xs[1] = 400 }
func addr(xs ...int)           { p := &xs[0]; *p = 500 }
func forward(xs ...int)        { write(xs...) }

type T struct{}

func (T) mwrite(xs ...int) { kept = xs; xs[0] = 600 }

func gwrite[E any](v E, xs ...E) { xs[0] = v }

type W interface{ iwrite(xs ...int) }

type P struct{}

func (*P) iwrite(xs ...int) { kept = xs; xs[2] = 800 }

func writeThenLen(xs ...int) int { xs[0] = 900; return len(xs) }

// The callees below only read their pack, or write a field of an element, so they may take the stack view. The view
// of a spread is the caller's own window; cap keeps the heap prologue, since the view spans only the length.
func capOf(xs ...int) int              { return cap(xs) }
func room(xs ...int) int               { return cap(xs) - len(xs) }
func copyOut(dst []int, xs ...int) int { return copy(dst, xs) }

type H struct{ xs []int }

func structWrite(xs ...H) { xs[0].xs = []int{5} }

func readThenKeep(xs ...int) int { n := xs[0] + len(xs); keep(xs...); return n }

func rangeThenKeep(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	keep(xs...)
	return t
}

func sum(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func sumThenWrite(xs ...int) int { t := sum(xs...); xs[0] = 50; return t }

type S struct{ a [3]int }

func main() {
	s := []int{1, 2, 3}
	keep(s...)
	kept[0] = 10
	fmt.Println("keep:", s)

	s = []int{1, 2, 3}
	r := ret(s...)
	r[0] = 20
	fmt.Println("return:", s, &r[0] == &s[0])

	s = []int{1, 2, 3}
	capture(s...)()
	fmt.Println("capture:", s)

	s = make([]int, 3, 5)
	appendIn(s...)
	fmt.Println("append within cap:", s, s[:3:3][:2], len(s[:4]), s[:4][3])

	s = []int{1, 2, 3}
	copyIn(s...)
	fmt.Println("copy:", s)

	s = []int{1, 2, 3}
	write(s...)
	fmt.Println("write:", s)

	s = []int{1, 2, 3}
	addr(s...)
	fmt.Println("addr:", s)

	s = []int{1, 2, 3}
	forward(s...)
	fmt.Println("forward:", s)

	s = []int{1, 2, 3}
	T{}.mwrite(s...)
	fmt.Println("method:", s, kept[0])

	s = []int{1, 2, 3}
	gwrite(700, s...)
	fmt.Println("generic:", s)

	f := write
	s = []int{1, 2, 3}
	f(s...)
	fmt.Println("func value:", s)

	var w W = &P{}
	s = []int{1, 2, 3}
	w.iwrite(s...)
	fmt.Println("interface:", s, kept[2])

	mv := T{}.mwrite
	s = []int{1, 2, 3}
	mv(s...)
	fmt.Println("method value:", s)

	s = []int{1, 2, 3}
	n := writeThenLen(s...)
	fmt.Println("write then len:", s, n)

	s = []int{1, 2, 3}
	readThenKeep(s...)
	kept[0] = 10
	fmt.Println("read then keep:", s)

	s = []int{1, 2, 3}
	rangeThenKeep(s...)
	kept[1] = 20
	fmt.Println("range then keep:", s)

	var arr [3]int
	keep(arr[:]...)
	kept[2] = 30
	fmt.Println("array slice spread:", arr)

	var st S
	keep(st.a[:]...)
	kept[0] = 40
	fmt.Println("field array spread:", st.a)

	s = []int{1, 2, 3}
	sumThenWrite(s...)
	fmt.Println("sum then write:", s)

	s = []int{1, 2, 3, 4}
	keep(s[1:3]...)
	kept[0] = 60
	fmt.Println("subslice spread:", s)

	s = make([]int, 2, 7)
	fmt.Println("cap:", capOf(s...), capOf(s[:1:4]...), room(s...))

	s = []int{1, 2, 3}
	dst := make([]int, 2)
	fmt.Println("copy source:", copyOut(dst, s...), dst)

	hs := []H{{}, {}}
	structWrite(hs...)
	fmt.Println("struct element field write:", hs)

	lit := []int{1, 2, 3}
	keep(lit[0], lit[1])
	kept[0] = 9
	fmt.Println("loose arguments stay private:", lit, kept)
}
