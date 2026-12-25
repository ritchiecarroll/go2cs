package main

import "fmt"

type T struct{ n int }
type P *T
type Ps []*T

func main() {
	var ps Ps
	var np P
	var p P = &T{1}
	ps = append(ps, np, p)
	p.n = 9
	fmt.Println(ps[0] == nil, ps[1].n, len(ps))
	ps[1].n = 11
	fmt.Println(p.n)
	fmt.Printf("%T %T\n", ps, ps[1])
}
