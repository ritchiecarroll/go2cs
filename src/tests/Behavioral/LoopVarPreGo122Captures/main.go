package main

import (
	"errors"
	"fmt"
)

// A file before Go 1.22 has one loop variable per loop, whatever its type: every closure below
// shares it, so each prints the variable's last value, and a closure's write is the loop's.

type T struct{ n int }

type I interface{ get() int }

func (t T) get() int { return t.n }

func show(label string, fs []func() int) {
	fmt.Print(label, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	var fs []func() int
	for _, p := range []*T{{1}, {2}} {
		fs = append(fs, func() int { return p.n })
	}
	show("pointer element", fs)

	fs = nil
	for _, x := range []I{T{1}, T{2}} {
		fs = append(fs, func() int { return x.get() })
	}
	show("interface element", fs)

	fs = nil
	for _, s := range [][]int{{1}, {2, 3}} {
		fs = append(fs, func() int { return len(s) })
	}
	show("slice element", fs)

	fs = nil
	for _, m := range []map[string]int{{"a": 1}, {"a": 2, "b": 3}} {
		fs = append(fs, func() int { return len(m) })
	}
	show("map element", fs)

	fs = nil
	for _, g := range []func() int{func() int { return 1 }, func() int { return 2 }} {
		fs = append(fs, func() int { return g() })
	}
	show("func element", fs)

	fs = nil
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
	}
	show("struct element", fs)

	var es []func() string
	for _, e := range []error{errors.New("a"), errors.New("b")} {
		es = append(es, func() string { return e.Error() })
	}
	fmt.Println("error element:", es[0](), es[1]())

	fs = nil
	for p := (&T{1}); p.n < 3; p = (&T{p.n + 1}) {
		fs = append(fs, func() int { return p.n })
	}
	show("three-clause pointer", fs)

	deferred()
	goroutines()

	var ps []*int
	fs = nil
	for _, v := range []int{1, 2} {
		ps = append(ps, &v)
		fs = append(fs, func() int { return v })
	}
	*ps[0] = 9
	show("address stored and captured", fs)

	fs = nil
	for i := 0; i < 2; i++ {
		p := &i
		fs = append(fs, func() int { return i + *p })
	}
	show("three-clause boxed", fs)

	var ws []func()
	for _, t := range []T{{1}, {2}} {
		ws = append(ws, func() { t.n += 10; fmt.Print(" ", t.n) })
	}
	fmt.Print("closure writes:")
	for _, w := range ws {
		w()
	}
	fmt.Println()

	perIteration()
}

func deferred() {
	fmt.Print("deferred:")
	defer fmt.Println()
	for _, t := range []T{{1}, {2}} {
		defer func() { fmt.Print(" ", t.n) }()
	}
}

func goroutines() {
	start := make(chan struct{})
	done := make(chan int)
	for _, t := range []T{{1}, {2}} {
		go func() {
			<-start
			done <- t.n
		}()
	}
	close(start)
	a, b := <-done, <-done
	fmt.Println("goroutines:", a, b)
}
