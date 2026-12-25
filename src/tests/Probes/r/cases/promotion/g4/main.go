package main

import "fmt"

type own struct{}

func (own) Decode() string { return "own" }

type inOwn struct{ own }
type A struct{ N int }
type T5 struct {
	inOwn
	A
}
type D3 T5

func main() {
	var d D3
	d.N = 4
	p := &d
	p.N++
	fmt.Println(d.Decode(), d.N, d.A.N)
}
