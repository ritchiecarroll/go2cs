package main

import "fmt"

type flag bool

type name string

type holder struct {
	f flag
	s name
	n int8
}

func (h *holder) set(f flag)          { h.f = f; fmt.Println("set", f) }
func (h *holder) label(s name)        { h.s = s; fmt.Println("label", s) }
func (h *holder) both(s name, f flag) { fmt.Println("both", s, f) }
func (h holder) val(f flag)           { fmt.Println("val", f) }
func free(f flag, s name)             { fmt.Println("free", f, s) }

func pair() (int, name) { return 1, "a" + "b" }

func work(h *holder, n int) {
	defer h.set(false)
	defer h.set(n > 1)
	defer h.label("c")
	defer h.label("c" + "d")
	defer h.both("x", true)
	defer h.val(true)
	defer free(true, "z")
	defer free(n == 2, "z"+"y")
}

func main() {
	h := &holder{}
	work(h, 2)
	done := make(chan bool)
	go func() { defer close(done); defer h.set(true) }()
	<-done
	i, s := pair()
	fmt.Println(i, s)
	var t name
	i, t = 2, "p"+"q"
	fmt.Println(i, t)
	list := []name{"a" + "b", "c"}
	fmt.Println(list)
}
