package main

import "fmt"

type S struct {
	N int
	A [2]int
}

func set[X any](p *X, v X) { *p = v }
func inc(p *S)             { p.N++; p.A[0]++ }
func num(p *int)           { *p += 5 }

func main() {
	p := &S{1, [2]int{1, 2}}
	set(&*p, S{N: 7})
	inc(&*p)
	inc(&(*p))
	q := &p.A[1]
	num(&*q)
	set(&*q, *q+1)
	fmt.Println(*p, *q)
	var z *S
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		inc(&*z)
	}()
}
