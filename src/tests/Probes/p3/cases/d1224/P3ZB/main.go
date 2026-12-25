package main

import (
	"errors"
	"fmt"

	"P3ZB/lib"
)

type box struct {
	System    int
	Microsoft string
}

func (b box) Sys() int { return b.System }

type named interface{ System() string }
type impl struct{ s string }

func (i impl) System() string { return "method " + i.s }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func locals() (int, string) {
	System := 4
	Microsoft := "local"
	f := func(d int) int { return System + d }
	defer func() { _ = recover() }()
	return f(1), Microsoft
}

func params(System int, Microsoft ...string) (int, int) {
	g := func() (int, error) { return System, errors.New("e") }
	n, _ := g()
	return n, len(Microsoft)
}

func main() {
	a, b := locals()
	c, d := params(5, "x", "y")
	line(1, a, b, c, d)
	bx := box{6, "f"}
	line(2, bx.System, bx.Microsoft, bx.Sys(), bx)
	var n named = impl{"i"}
	line(3, n.System(), impl{"j"}.System())
	t := lib.T{System: func(v int) int { return v * 2 }}
	line(4, lib.System(7), lib.Microsoft, lib.Go, t.System(1), t.Microsoft())
	sum := 0
	lib.Each(func(v int) { sum += v }, func(v int) { sum += 10 * v })
	line(5, sum)
	fs := []func(int) string{lib.System, func(v int) string { return fmt.Sprint(v) }}
	line(6, fs[0](8), fs[1](9), len(fs))
}
