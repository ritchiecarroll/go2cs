package main

import "fmt"

type Bool bool
type Str string

const cStr = "x"

type H struct{ done chan string }

func (h H) setB(b Bool) { h.done <- fmt.Sprint("b", b) }
func (h H) setS(s Str)  { h.done <- fmt.Sprint("s", s) }

func main() {
	h := H{make(chan string)}
	go h.setB(true)
	fmt.Println(<-h.done)
	go h.setS("lit")
	fmt.Println(<-h.done)
	go h.setS(cStr)
	fmt.Println(<-h.done)
}
