package main

import "fmt"

type P struct{ n int }

func (p *P) Get() int { return p.n }

type G interface{ Get() int }

func main() {
	p := &P{3}
	g := interface{ Get() int }(p)
	fmt.Println(g.Get())
	var gg G = interface{ Get() int }(p)
	fmt.Println(gg.Get())
}
