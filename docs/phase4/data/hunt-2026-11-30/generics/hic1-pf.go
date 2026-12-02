package main

import "fmt"

type namer interface{ Name() string }

type both interface {
	Name() string
	Age() int
}

type P struct{ n string }

func (p *P) Name() string {
	if p == nil {
		return "nil P"
	}
	return p.n
}
func (p *P) Age() int { return 3 }

func zeroOf[T both](_ T) namer {
	var z T
	return z
}

func main() {
	p := &P{"p"}
	fmt.Println(zeroOf(p) == nil, zeroOf(p).Name())
	fmt.Println(zeroOf[*P](p) == nil, zeroOf[*P](p).Name())
	var b both = p
	fmt.Println(zeroOf(b) == nil)
}
