package main

import (
	"errors"
	"fmt"
)

type T struct{ n int }

type I interface{ N() int }

func (t T) N() int { return t.n }

func ptrs() {
	var fs []func() int
	for _, p := range []*T{{1}, {2}} {
		fs = append(fs, func() int { return p.n })
	}
	fmt.Println(fs[0](), fs[1]())
}

func ifaces() {
	var fs []func() int
	for _, x := range []I{T{1}, T{2}} {
		fs = append(fs, func() int { return x.N() })
	}
	fmt.Println(fs[0](), fs[1]())
}

func errs() {
	var fs []func() string
	for _, err := range []error{errors.New("a"), errors.New("b")} {
		fs = append(fs, func() string { return err.Error() })
	}
	fmt.Println(fs[0](), fs[1]())
}

func slices() {
	var fs []func() int
	for _, s := range [][]int{{1}, {2}} {
		fs = append(fs, func() int { return s[0] })
	}
	fmt.Println(fs[0](), fs[1]())
}

func maps() {
	var fs []func() int
	for _, m := range []map[string]int{{"a": 1}, {"a": 2}} {
		fs = append(fs, func() int { return m["a"] })
	}
	fmt.Println(fs[0](), fs[1]())
}

func funcs() {
	var fs []func() int
	for _, f := range []func() int{func() int { return 1 }, func() int { return 2 }} {
		fs = append(fs, func() int { return f() })
	}
	fmt.Println(fs[0](), fs[1]())
}

func three() {
	var fs []func() int
	for p := (&T{1}); p.n < 3; p = (&T{p.n + 1}) {
		fs = append(fs, func() int { return p.n })
	}
	fmt.Println(fs[0](), fs[1]())
}

func gos() {
	done := make(chan int)
	for _, t := range []T{{1}, {2}} {
		go func() { done <- t.n }()
	}
	a, b := <-done, <-done
	fmt.Println(a + b)
}

func defers() {
	for _, t := range []T{{1}, {2}} {
		defer func() { fmt.Print(t.n, " ") }()
	}
}

func main() {
	ptrs()
	ifaces()
	errs()
	slices()
	maps()
	funcs()
	three()
	gos()
	defers()
	fmt.Println()
}
