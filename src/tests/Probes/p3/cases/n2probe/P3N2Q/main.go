package main

import (
	"fmt"

	"P3N2Q/lib"
)

func f7(p *lib.PtrIn) {
	defer p.Inc()
	defer p.Add(2)
	p.Reset()
}

func f8(p lib.PtrIn) {
	defer p.Inc()
}

func g7(p *lib.PtrIn, ch chan int) { go p.Send(ch) }

func main() {
	a := lib.NewPtrIn()
	keep := *a
	f7(a)
	fmt.Println(a.N(), keep.N())
	f8(keep)
	fmt.Println(keep.N())
	ch := make(chan int)
	g7(a, ch)
	fmt.Println(<-ch)
}
