package main

import (
	"errors"
	"fmt"
)

type wrap struct{ err error }

func (w wrap) Error() string { return "wrap: " + w.err.Error() }
func (w wrap) Unwrap() error { return w.err }

type P struct{ n int }

func (p *P) Get() int { return p.n }

func show(v any) {
	if g, ok := v.(interface{ Get() int }); ok {
		fmt.Println("getter", g.Get())
		return
	}
	fmt.Println("not a getter")
}

func main() {
	var e error = wrap{errors.New("inner")}
	if u, ok := e.(interface{ Unwrap() error }); ok {
		fmt.Println(u.Unwrap())
	}
	show(&P{5})
	show(P{6})
	switch x := any(&P{7}).(type) {
	case interface{ Get() int }:
		fmt.Println("switch", x.Get())
	default:
		fmt.Println("default")
	}
}
