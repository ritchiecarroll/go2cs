package main

import "fmt"

type S struct{ A, B int }

func Make[T any]() *T { return new(T) }

func Set[T any](p *T, v T) { *p = v }

func main() {
	p := Make[S]()
	p.A = 2
	q := Make[int]()
	*q += 5
	Set(q, *q*2)
	fmt.Println(*p, *q, *Make[string]() == "", *new(S))
	ps := Make[[]int]()
	*ps = append(*ps, 1, 2)
	fmt.Println(*ps, len(*ps))
	pp := Make[*S]()
	fmt.Println(*pp == nil)
	*pp = p
	(*pp).B = 9
	fmt.Println(*p)
}
