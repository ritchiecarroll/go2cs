// IteratorForeach: iterators that only do `if !yield(x) { return }` are C# iterators (`yield return`), and loops over
// their calls are `foreach` (J627). Every row prints what Go prints.
package main

import (
	"fmt"
	"iter"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"strings"
)

type Stack struct {
	items []int
	name  string
}

// All is a pointer method; it reads the stack when it runs, not when it is called.
func (s *Stack) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := len(s.items) - 1; i >= 0; i-- {
			if !yield(s.items[i]) {
				return
			}
		}
	}
}

// Each is a value method with a final yield.
func (s Stack) Each() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, v := range s.items {
			if !yield(i, s.name+fmt.Sprint(v)) {
				return
			}
		}
		yield(-1, "end")
	}
}

type Grid struct{ cells [4]int }

// Cells ranges over a copy of the array, as Go does.
func (g *Grid) Cells() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, c := range g.cells {
			if !yield(c) {
				return
			}
		}
	}
}

// Words writes the captured parameter, so a second run of one sequence starts where the first left it.
func Words(text string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for {
			i := strings.IndexByte(text, ' ')
			if i < 0 {
				break
			}
			if !yield(text[:i]) {
				return
			}
			text = text[i+1:]
		}
		yield(text)
	}
}

// Fib leaves its last loop with a break.
func Fib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 1, 1
		for {
			if !yield(a) {
				break
			}
			a, b = b, a+b
		}
	}
}

// Count is used by two nested loops.
func Count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// Keyed yields two values, over a sorted copy of a map's keys.
func Keyed(m map[string]int) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k, m[k]) {
				return
			}
		}
	}
}

// Boxed yields untyped constants into an interface.
func Boxed() iter.Seq[any] {
	return func(yield func(any) bool) {
		if !yield("s") {
			return
		}
		if !yield(1) {
			return
		}
		if !yield(nil) {
			return
		}
	}
}

// Numbers is a generic iterator that calls a function for each element.
func Numbers[T, U any](values []T, f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for _, v := range values {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Wrap returns nil or another iterator function's sequence.
func Wrap(ok bool) iter.Seq[int] {
	if !ok {
		return nil
	}
	return Fib()
}

// Checked indexes past its slice after the first value.
func Checked(values []int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range len(values) + 1 {
			if !yield(values[i]) {
				return
			}
		}
	}
}

// Deferred has a defer of its own, so it stays a function and its loops run it on a coroutine.
func Deferred() iter.Seq[int] {
	return func(yield func(int) bool) {
		defer fmt.Println("Deferred: done")
		for i := range 10 {
			if !yield(i) {
				return
			}
		}
	}
}

// Ignores goes on after false, which Go answers with a panic.
func Ignores() iter.Seq[int] {
	return func(yield func(int) bool) {
		yield(1)
		yield(2)
	}
}

func caller() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

// Named reports the function the iterator is running in.
//
//go:noinline
func Named() iter.Seq[string] {
	return func(yield func(string) bool) {
		if !yield(caller()) {
			return
		}
	}
}

// Cell holds an array, so every transfer of one is a copy.
type Cell struct {
	n int
	a [2]int
}

var cell Cell

// Cells yields the same variable twice and writes it in between.
func Cells() iter.Seq2[Cell, [2]int] {
	return func(yield func(Cell, [2]int) bool) {
		arr := [2]int{1, 2}
		for range 2 {
			cell.n++
			if !yield(cell, arr) {
				return
			}
			cell.a[0] += 100
			arr[0] += 100
		}
	}
}

func Arrays() iter.Seq[[2]int] {
	return func(yield func([2]int) bool) {
		arr := [2]int{3, 4}
		for range 2 {
			if !yield(arr) {
				return
			}
			arr[0] += 100
		}
	}
}

// copies writes each yielded value and keeps it past the iterator's own writes.
func copies() {
	var kept []Cell
	for g, a := range Cells() {
		g.a[1] = 10
		a[1] = 20
		kept = append(kept, g)
		fmt.Println(g, a)
	}
	fmt.Println(cell, kept)
	var arrays [][2]int
	for a := range Arrays() {
		arrays = append(arrays, a)
		a[1] = 30
		fmt.Println(a)
	}
	fmt.Println(arrays)
	var last [2]int
	for last = range Arrays() {
		last[1] = 40
		fmt.Println(last)
	}
	fmt.Println(last)
	var funcs []func() [2]int
	for a := range Arrays() {
		funcs = append(funcs, func() [2]int { return a })
		a[1] = 50
	}
	fmt.Println(funcs[0](), funcs[1]())
}

func find(want int) (int, bool) {
	for i := range Count(10) {
		for j := range Count(10) {
			if i*10+j == want {
				return i + j, true
			}
		}
	}
	return 0, false
}

func recovered(values []int) {
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	for v := range Checked(values) {
		fmt.Println(v)
	}
}

func inBody() {
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	for v := range Count(3) {
		defer fmt.Println("deferred", v)
		if v == 1 {
			panic("in the body")
		}
	}
}

func inRange(seq iter.Seq[int]) {
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	for v := range seq {
		fmt.Println(v)
	}
}

// Values yields values by index with no end test: reading past the last one panics inside the iterator.
//
//go:noinline
func Values(values []int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; ; i++ {
			if !yield(values[i]) {
				return
			}
		}
	}
}

func take(values []int, n int) (sum int) {
	for v := range Values(values) {
		sum += v
		if n--; n == 0 {
			break
		}
	}
	return
}

// pastEnd takes more values than there are, so the panic is raised inside the iterator, under the loop.
func pastEnd() {
	values := []int{1, 2, 3}
	fmt.Println(take(values, 2))
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	take(values, 5)
}

// Pairs returns nil or another iterator method's sequence of pairs.
func Pairs(ok bool) iter.Seq2[int, string] {
	if !ok {
		return nil
	}
	return Stack{items: []int{1}, name: "p"}.Each()
}

// A range over a nil iterator panics as a call of nil does, and a deferred call can recover it.
func rangeNil(pairs bool) {
	defer func() {
		fmt.Println("recovered:", recover())
	}()
	if !pairs {
		for v := range Wrap(false) {
			fmt.Println(v)
		}
	}
	for k, v := range Pairs(false) {
		fmt.Println(k, v)
	}
}

func main() {
	s := &Stack{items: []int{1, 2, 3}, name: "n"}
	all := s.All()
	s.items = append(s.items, 4)
	for v := range all {
		fmt.Println(v)
	}
	for i, v := range s.Each() {
		if i == 2 {
			continue
		}
		fmt.Println(i, v)
	}
	g := &Grid{cells: [4]int{1, 2, 3, 4}}
	for c := range g.Cells() {
		g.cells[3] = 9
		fmt.Println(c)
	}

	words := Words("a bb ccc")
	for w := range words {
		w += "!"
		fmt.Println(w)
		break
	}
	for w := range words {
		fmt.Println(w)
	}

	var funcs []func()
	var pointers []*int
	for n := range Fib() {
		if n > 20 {
			break
		}
		funcs = append(funcs, func() { fmt.Print(n, " ") })
		pointers = append(pointers, &n)
	}
	for i, f := range funcs {
		f()
		fmt.Print(*pointers[i], " ")
	}
	fmt.Println()

	fmt.Println(find(23))
	fmt.Println(find(200))

outer:
	for i := range Count(3) {
		for j := range Count(3) {
			if j == 2 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			fmt.Println(i, j)
		}
	}

	var key string
	var total int
	for key, total = range Keyed(map[string]int{"b": 2, "a": 1}) {
		fmt.Println(key, total)
	}
	fmt.Println(key, total)
	for key := range Keyed(map[string]int{"c": 3}) {
		fmt.Println(key)
	}
	for range Count(2) {
		fmt.Println("again")
	}
	for v := range Boxed() {
		fmt.Printf("%T %v\n", v, v)
	}
	for v := range Numbers([]int{1, 2}, func(v int) string { return strings.Repeat("x", v) }) {
		fmt.Println(v)
	}

	// Called as a function, and pulled.
	Count(5)(func(v int) bool {
		fmt.Println("yielded", v)
		return v < 2
	})
	next, stop := iter.Pull(Count(3))
	for {
		v, ok := next()
		if !ok {
			break
		}
		fmt.Println("pulled", v)
	}
	stop()
	fmt.Println(slices.Collect(Count(4)))

	recovered([]int{7, 8})
	inBody()
	inRange(nil)
	inRange(Wrap(false))
	for v := range Wrap(true) {
		if v > 3 {
			break
		}
		fmt.Println(v)
	}

	for v := range Deferred() {
		if v == 2 {
			break
		}
		fmt.Println(v)
	}
	inRange(Ignores())
	func() {
		defer func() {
			fmt.Println("recovered:", recover())
		}()
		for v := range Ignores() {
			fmt.Println(v)
			break
		}
	}()

	for name := range Named() {
		fmt.Println(name)
		fmt.Println(caller())
	}
	first, second := Named(), Fib()
	fmt.Println(runtime.FuncForPC(reflect.ValueOf(first).Pointer()).Name())
	fmt.Println(reflect.ValueOf(first).Pointer() == reflect.ValueOf(Named()).Pointer(),
		reflect.ValueOf(first).Pointer() == reflect.ValueOf(second).Pointer())

	var seq any = Fib()
	fmt.Printf("%T\n", seq)
	copies()
	pastEnd()
	rangeNil(false)
	rangeNil(true)
}
