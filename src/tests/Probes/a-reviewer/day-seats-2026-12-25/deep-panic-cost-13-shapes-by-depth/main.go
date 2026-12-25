// What a panic costs on its way up, at two depths: a cost that grows with the square shows in the ratio (row 539).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func nop() {}

var sink int

func t1(n int) {
	defer nop()
	if n == 0 {
		panic("t1")
	}
	t1(n - 1)
}

func t2(n int) {
	defer func() {
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	if n == 0 {
		panic("t2")
	}
	t2(n - 1)
}

func t3(n int) {
	defer func() {
		panic(n)
	}()
	if n == 0 {
		panic("t3")
	}
	t3(n - 1)
}

func t4(n int) {
	for i := 0; i < n; i++ {
		defer nop()
	}
	panic("t4")
}

func t5(n int) {
	for i := 0; i < n; i++ {
		defer func() { panic(i) }()
	}
	panic("t5")
}

func seq(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func t6(n int) {
	defer nop()
	for i := range seq(2) {
		if i == 1 {
			if n == 0 {
				panic("t6")
			}
			t6(n - 1)
		}
	}
}

func t7(n int) {
	defer func() {
		var pcs [8]uintptr
		sink += runtime.Callers(0, pcs[:])
	}()
	if n == 0 {
		panic("t7")
	}
	t7(n - 1)
}

func t9(n int, m map[int]int) {
	defer nop()
	if n == 0 {
		m[1] = 1
	}
	t9(n-1, m)
}

func t10(n int) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprint("x"))
		}
	}()
	if n == 0 {
		panic("t10")
	}
	t10(n - 1)
}

func t11f(n int) {
	defer nop()
	if n == 0 {
		panic("t11")
	}
	t11g(n - 1)
}

func t11g(n int) {
	if n == 0 {
		panic("t11g")
	}
	t11f(n - 1)
}

func t12(n int) {
	defer nop()
	defer nop()
	defer nop()
	defer nop()
	if n == 0 {
		panic("t12")
	}
	t12(n - 1)
}

func t13(n int) {
	defer func() {
		defer nop()
		func() {
			defer func() { recover() }()
			panic("inner")
		}()
	}()
	if n == 0 {
		panic("t13")
	}
	t13(n - 1)
}

func timed(name string, n int, f func(int), big bool) {
	done := make(chan string)
	start := time.Now()
	go func() {
		var got string
		func() {
			defer func() {
				r := recover()
				if big {
					pcs := make([]uintptr, 400000)
					sink += runtime.Callers(0, pcs) * 0
				}
				got = fmt.Sprint(r)
			}()
			f(n)
		}()
		done <- got
	}()
	got := <-done
	fmt.Println(name, n, "recovered", got)
	fmt.Fprintf(os.Stderr, "%s n=%d ms=%d\n", name, n, time.Since(start).Milliseconds())
}

func main() {
	type unit struct {
		name string
		f    func(int)
		big  bool
	}
	units := []unit{
		{"t01 every level defers", t1, false},
		{"t02 recover and panic again", t2, false},
		{"t03 each deferred call panics", t3, false},
		{"t04 n deferred calls in one function", t4, false},
		{"t05 n deferred calls that panic in one function", t5, false},
		{"t06 range over func at each level", t6, false},
		{"t07 Callers in each deferred call", t7, false},
		{"t08 every level defers, Callers at the top", t1, true},
		{"t09 nil map write at the bottom", func(n int) { t9(n, nil) }, false},
		{"t10 recover and panic a new value", t10, false},
		{"t11 every other function defers", t11f, false},
		{"t12 four defers a level", t12, false},
		{"t13 each deferred call panics and recovers inside", t13, false},
	}
	// no arguments: every unit once at 300 levels. Arguments: a unit's first three letters, then the depths.
	if len(os.Args) < 3 {
		for _, u := range units {
			timed(u.name, 300, u.f, u.big)
		}
		return
	}
	for _, u := range units {
		if u.name[:3] != os.Args[1] {
			continue
		}
		for _, a := range os.Args[2:] {
			n, _ := strconv.Atoi(a)
			timed(u.name, n, u.f, u.big)
		}
	}
}
