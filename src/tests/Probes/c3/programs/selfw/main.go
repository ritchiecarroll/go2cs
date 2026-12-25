package main

import "fmt"

type Pairing[T, K any] interface {
	With(K) T
	Get() K
}

type P struct{ s string }

func (p *P) With(s string) *P { return &P{p.s + s} }
func (p *P) Get() string      { return p.s }

func twice[T Pairing[T, K], K any](x T, k K) T { return x.With(k).With(k) }

func main() {
	var w Pairing[*P, string] = &P{"a"}
	fmt.Println(w.Get(), w.With("b").Get(), w.With("c").s, twice(&P{"z"}, "y").s)
}
