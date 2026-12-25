package main

import (
	"fmt"
	"x_sp/lib"
)

func full[T any](n string, s []T) { fmt.Println(n, len(s), cap(s), s[:cap(s)]) }

func try(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("PANIC", r)
		}
	}()
	f()
}

func main() {
	try(func() { full("rows", append(lib.Rows, [3]int{9})) })
	try(func() { full("grow", lib.Grow(lib.Rows, 2)) })
	try(func() { full("zeros", lib.Zeros(lib.Rows, 2)) })
	try(func() { full("empty zeros", lib.Zeros(lib.Empty, 2)) })
	try(func() { full("cap", lib.Zeros(lib.Cap(), 2)) })
	try(func() { full("cap1", lib.Zeros(lib.Cap(), 1)) })
	try(func() { full("mk", lib.Mk(5)) })
	try(func() { full("mk0", append(lib.Mk(0), [3]int{1}, [3]int{1}, [3]int{1})) })
	try(func() { full("mk5", lib.Zeros(lib.Mk(5), 1)) })
	try(func() { full("mk5r", lib.Zeros(lib.Mk(5)[:0], 7)) })
	try(func() { full("mk5e", lib.Zeros(lib.Mk(5)[5:], 7)) })
	try(func() { full("cells", append(lib.Cells(), lib.Cell{})) })
	try(func() { full("cells2", lib.Zeros([]lib.Cell(nil), 2)) })
	try(func() { full("named", lib.Named()) })
	try(func() { full("named nil", lib.Zeros([]lib.Row(nil), 2)) })
	try(func() { full("named grow", lib.Grow([]lib.Row(nil), 3)) })
	try(func() {
		var q lib.Q[[2]string]
		for i := range 3 {
			q.Push([2]string{fmt.Sprint(i)})
		}
		fmt.Printf("%q\n", q.All())
		q.Extend(4)
		a := q.All()
		a[len(a)-1][1] = "z"
		fmt.Printf("%q\n", a)
	})
	try(func() {
		var q lib.Q[lib.Cell]
		q.Extend(1)
		q.Push(lib.Cell{})
		q.Push(lib.Cell{})
		fmt.Println(q.All())
	})
}
