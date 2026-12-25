package main

import "fmt"

type T struct{ n int }

// Send waits for the gate, so the receiver it prints is the one the go statement bound.
func (t T) Send(gate <-chan struct{}, c chan<- int) { <-gate; c <- t.n }
func (t *T) Plus(k int)                             { t.n += k }

type H struct{ *T }

func main() {
	p := &T{1}
	h := H{&T{10}}
	v := T{20}
	gate := make(chan struct{})
	c1, c2, c3 := make(chan int), make(chan int), make(chan int)
	go (p.Send)(gate, c1)
	go (h.Send)(gate, c2)
	go (v.Send)(gate, c3)
	p.Plus(100)
	h.Plus(100)
	v.Plus(100)
	close(gate)
	fmt.Println(<-c1, <-c2, <-c3)
}
