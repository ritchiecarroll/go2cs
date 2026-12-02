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

func (v V) Name() string { return v.n }
func (v V) Age() int     { return 4 }

func conv[T both](v T) namer { return v }

func explicit[T both](v T) namer { return namer(v) }

func assign[T both](v T) bool {
	var n namer = v
	return n == nil
}

func main() {
	var b both
	fmt.Println(conv(b) == nil, explicit(b) == nil, assign(b))
	b = &P{"p"}
	fmt.Println(conv(b).Name(), explicit(b).Name(), assign(b))
	var np *P
	fmt.Println(conv(np) == nil, conv(np).Name(), assign(np))
	fmt.Println(conv(V{"v"}).Name(), explicit(V{"v"}).Name())
}
