package main

import "fmt"

type Pairing[T Pairing[T, K], K any] interface {
	With(K) T
	Get() K
}

type P struct{ s string }

func (p *P) With(s string) *P { return &P{p.s + s} }
func (p *P) Get() string      { return p.s }

func main() {
	var w Pairing[*P, string] = &P{"a"}
	fmt.Println(w.Get(), w.With("b").Get(), w.With("c").s)
}
