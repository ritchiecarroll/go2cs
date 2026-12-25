package main

import "fmt"

type name string

type H struct{}

func (h *H) many(a int, n ...name) { fmt.Println("many", a, n) }
func tail(n ...name)               { fmt.Println("tail", n) }

func main() {
	h := &H{}
	defer h.many(1, "a", "b")
	defer tail("a", "b", "c")
	defer tail("a", "", "c")
	c := make(chan bool)
	go func() { defer close(c); tail("x", "y") }()
	<-c
}
