package main

import "fmt"

type Cell[T any] struct{ v T }

// a: a blank named result, two named results of one field, a named result beside an unnamed-typed one
func blank[T any]() (_ T, n int) { n = 1; return }

func two[T any](a T) (x, y T) { y = a; return }

// b: a named result in a func literal inside a generic function, and in a nested literal
func lit[T any]() T {
	g := func() (r T) { return }
	return g()
}

func nested[T any]() T {
	g := func() T {
		h := func() (r T, ok bool) { ok = true; return }
		v, _ := h()
		return v
	}
	return g()
}

// c: a named result whose type holds T: a struct, an array of T, a slice, a pointer
func cell[T any]() (c Cell[T]) { return }

func arr[T any]() (a [2]T) { return }

func sl[T any]() (s []T, p *T) { return }

// d: a named result a deferred closure reads and writes
func deferred[T any](v T) (r T) {
	defer func() { r = v }()
	return
}

// e: a generic type's method with a named result (no companion)
type Box[T any] struct{ v T }

func (b Box[T]) Named() (r T) { r = b.v; return }

// f: a named result that only a recover path shows
func rec[T any](v T, fail bool) (r T, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%v", e)
		}
	}()
	if fail {
		panic("boom")
	}
	return v, nil
}

func try(name string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name+": panic:", e)
		}
	}()
	fmt.Println(name+":", f())
}

func main() {
	try("blank", func() string { return fmt.Sprint(blank[[2]int]()) })
	try("two", func() string { return fmt.Sprint(two([2]int{1, 2})) })
	try("lit", func() string { return fmt.Sprint(lit[[2]int]()) })
	try("nested", func() string { return fmt.Sprint(nested[[3]int]()) })
	try("cell", func() string { return fmt.Sprint(cell[[2]int]()) })
	try("arr", func() string { return fmt.Sprint(arr[[2]int]()) })
	try("sl", func() string { s, p := sl[[2]int](); return fmt.Sprint(s == nil, p == nil) })
	try("deferred", func() string { return fmt.Sprint(deferred([2]int{5, 6})) })
	try("method", func() string { return fmt.Sprint(Box[[2]int]{[2]int{7, 8}}.Named()) })
	try("rec ok", func() string { return fmt.Sprint(rec([2]int{9, 9}, false)) })
	try("rec fail", func() string { return fmt.Sprint(rec([2]int{9, 9}, true)) })
}
