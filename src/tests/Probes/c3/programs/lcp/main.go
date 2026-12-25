package main

import "fmt"

type Keyed[T Keyed[T]] interface {
	Double() T
	Key() string
}
type S struct{ n int }

func (s *S) Double() *S  { return &S{s.n * 2} }
func (s *S) Key() string { return fmt.Sprint("k", s.n) }

func main() {
	var p Keyed[*S] = &S{7}
	fmt.Println(p.Key())
	q := p.Double()
	fmt.Println(q.n, p.Double().n)
	fmt.Println(q.Key(), p.Double().Key())
	q.n = 5
	var r *S = p.Double()
	fmt.Println(q.n, r.n, q == r)
}
