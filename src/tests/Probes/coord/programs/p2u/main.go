package main

import (
	"fmt"

	"example.com/p2u/lib"
)

type T struct{ lib.Outer }

func (T) m() string { return "main's own" }

type D struct{ lib.Direct }

func (D) m() string { return "main's own" }

type P struct{ lib.Plain }

func (P) m() string { return "main's own" }

type own interface{ m() string }

func call(v any) string {
	if i, ok := v.(own); ok {
		return i.m()
	}
	return "no own"
}

func main() {
	t, d, p := T{lib.New()}, D{lib.NewD()}, P{lib.NewP()}
	fmt.Println("lib asks:", lib.Call(t), lib.Call(d), lib.Call(p), lib.Call(&t), lib.Call(&d), lib.Call(&p))
	fmt.Println("lib takes:", lib.Take(t), lib.Take(d), lib.Take(p), lib.Take(&t), lib.Take(&d), lib.Take(&p))
	fmt.Println("main asks:", call(t), call(d), call(p), call(&t), call(&d), call(&p))
	fmt.Println("main asks lib's:", call(lib.New()), call(lib.NewD()), call(lib.NewP()))
}
