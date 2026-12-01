package main

import "fmt"

type T struct{ n int }

func (t T) show(tag string)   { fmt.Println(tag, "value recv", t.n) }
func (t *T) pshow(tag string) { fmt.Println(tag, "ptr recv", t.n) }

func trace(s string) string { fmt.Println("enter", s); return s }
func un(s string)           { fmt.Println("leave", s) }

func a() {
	defer un(trace("a"))
	fmt.Println("in a")
}

func main() {
	x := 1
	defer fmt.Println("deferred x =", x)
	x = 2
	t := T{1}
	defer t.show("1")
	defer t.pshow("2")
	f := t.show
	defer f("3")
	t.n = 5
	a()
	for i := range 3 {
		defer func(v int) { fmt.Println("arg", v, "cap", i) }(i * 10)
	}
	var fn func()
	defer func() { fmt.Println("recovered nil func:", recover() != nil) }()
	defer fn()
	fmt.Println("end main", x)
}
