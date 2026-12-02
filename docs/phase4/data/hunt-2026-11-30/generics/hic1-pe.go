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

type V struct{ n string }

func (v V) Name() string { return "v" + v.n }
func (v V) Age() int     { return 4 }

func zero[T both]() namer {
	var z T
	return z
}

func main() {
	fmt.Println(zero[*P]() == nil, zero[*P]().Name())
	fmt.Println(zero[V]().Name())
	fmt.Println(zero[both]() == nil)
}
