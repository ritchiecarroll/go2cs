package main

import (
	"fmt"

	"P3N2P/lib"
)

func f7(p *lib.PtrIn) {
	defer p.Inc()
	defer p.Add(2)
}

func g7(p *lib.PtrIn, ch chan int) { go p.Send(ch) }

func main() {
	a := lib.NewPtrIn()
	f7(a)
	fmt.Println(a.N())
	ch := make(chan int)
	g7(a, ch)
	fmt.Println(<-ch)
}
