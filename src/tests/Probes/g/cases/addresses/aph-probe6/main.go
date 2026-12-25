package main

import "fmt"

type S struct{ n, k int }

func (s *S) Inc() { s.n++ }

type A [2]S

func (r *A) paren() {
	(r)[1].Inc()
	((r))[0].Inc()
	f := (r)[0].Inc
	f()
}

func main() {
	x := A{{n: 1}, {n: 1}}
	x.paren()
	fmt.Println(x[0].n, x[1].n)
}
