package main

import "fmt"

type N int

func (n N) show(tag string) { fmt.Println(tag, n) }

type S string

func (s S) show() { fmt.Println("S", s) }

func main() {
	n := N(1)
	s := S("a")
	defer n.show("defer")
	defer s.show()
	done := make(chan bool)
	go func() { <-done }()
	n = 2
	s = "b"
	close(done)
}
