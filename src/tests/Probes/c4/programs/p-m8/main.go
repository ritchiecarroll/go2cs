package main

import "fmt"

type Handler func(string) string

func (h Handler) Invoke(s string) string { return "[" + h(s) + "]" }

type Invoker interface{ Invoke(string) string }

type Hook func()

func (h Hook) Invoke() { fmt.Print("before "); h(); fmt.Println(" after") }

type Err func() error

func (e Err) Invoke() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return e()
}

type HP func(int) int

func (h *HP) Invoke(i int) int { return (*h)(i) + 1 }

type Mid struct{ Handler }

func main() {
	h := Handler(func(s string) string { return s + s })
	fmt.Println(h.Invoke("a"))
	var iv Invoker = h
	fmt.Println(iv.Invoke("b"))
	f := h.Invoke
	fmt.Println(f("c"), Handler.Invoke(h, "d"), Mid{h}.Invoke("e"))
	Hook(func() { fmt.Print("run") }).Invoke()
	hp := HP(func(i int) int { return i })
	fmt.Println(hp.Invoke(1), (&hp).Invoke(1))
	fmt.Println(Err(func() error { panic("boom") }).Invoke())
}
