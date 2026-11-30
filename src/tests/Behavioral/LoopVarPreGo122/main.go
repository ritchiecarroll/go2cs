package main

import (
	"fmt"
	"strings"
)

// This module declares go 1.21, so every loop in this file has ONE variable per loop: a closure,
// a stored address or a deferred closure sees the variable's final value. The go1.22 file beside
// it is upgraded by its build line and keeps per-iteration variables.

func threeClauseClosure() {
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	var r []int
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("three-clause closure:", r)
}

func threeClauseAddress() {
	var ps []*int
	for i := 0; i < 3; i++ {
		ps = append(ps, &i)
	}
	fmt.Println("three-clause address:", *ps[0], *ps[1], *ps[2], ps[0] == ps[2])
}

func threeClauseBodyWrite() {
	var fs []func() int
	for i := 0; i < 9; i++ {
		fs = append(fs, func() int { return i })
		i += 2
	}
	var r []int
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("three-clause body write:", r)
}

func threeClauseLabeled() {
	var fs []func() string
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 2 {
				continue outer
			}
			fs = append(fs, func() string { return fmt.Sprint(i, j) })
		}
	}
	var r []string
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("three-clause labeled:", strings.Join(r, " "))
}

func deferredClosures() {
	for i := 0; i < 3; i++ {
		defer func() { fmt.Print(" defer-closure ", i) }()
	}
	for i := 0; i < 3; i++ {
		defer fmt.Print(" defer-arg ", i)
	}
	fmt.Print("deferred:")
}

func goroutineCapture() {
	start := make(chan struct{})
	done := make(chan int)
	for i := 0; i < 3; i++ {
		go func() {
			<-start
			done <- i
		}()
	}
	// Each goroutine reads the shared variable after the loop has ended, so each sees 3.
	close(start)
	r := []int{<-done, <-done, <-done}
	fmt.Println("goroutine capture:", r)
}

func rangeSliceClosure() {
	var fs []func() string
	for i, s := range []string{"a", "b", "c"} {
		fs = append(fs, func() string { return fmt.Sprint(i, s) })
	}
	var r []string
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("range slice closure:", strings.Join(r, " "))
}

func rangeSliceAddress() {
	var ps []*int
	for _, v := range []int{7, 8, 9} {
		ps = append(ps, &v)
	}
	fmt.Println("range slice address:", *ps[0], *ps[1], *ps[2], ps[0] == ps[2])
}

func rangeArrayAndString() {
	var fs []func() int
	for _, v := range [3]int{4, 5, 6} {
		fs = append(fs, func() int { return v })
	}
	for i := range "xyz" {
		fs = append(fs, func() int { return i })
	}
	var ps []*rune
	for _, c := range "hé!" {
		ps = append(ps, &c)
	}
	var r []int
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("range array and string:", r, string(*ps[0]), ps[0] == ps[1])
}

func rangeMapAndChan() {
	m := map[string]int{"k": 1}
	var fs []func() string
	for k, v := range m {
		fs = append(fs, func() string { return fmt.Sprint(k, v) })
	}
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	var ps []*int
	for x := range ch {
		ps = append(ps, &x)
	}
	fmt.Println("range map and chan:", fs[0](), *ps[0], *ps[2], ps[0] == ps[2])
}

func rangeBodyWrite() {
	var fs []func() int
	for _, v := range []int{1, 2, 3} {
		v *= 10
		fs = append(fs, func() int { return v })
	}
	fmt.Println("range body write:", fs[0](), fs[1](), fs[2]())
}

func sameNameSiblings() {
	var fs []func() int
	for i := 0; i < 2; i++ {
		fs = append(fs, func() int { return i })
	}
	for i := 10; i < 12; i++ {
		fs = append(fs, func() int { return i })
	}
	for _, i := range []int{20, 21} {
		fs = append(fs, func() int { return i })
	}
	var r []int
	for _, f := range fs {
		r = append(r, f())
	}
	fmt.Println("same-name siblings:", r)
}

func main() {
	threeClauseClosure()
	threeClauseAddress()
	threeClauseBodyWrite()
	threeClauseLabeled()
	deferredClosures()
	fmt.Println()
	goroutineCapture()
	rangeSliceClosure()
	rangeSliceAddress()
	rangeArrayAndString()
	rangeMapAndChan()
	rangeBodyWrite()
	sameNameSiblings()
	perIterationFile()
}
