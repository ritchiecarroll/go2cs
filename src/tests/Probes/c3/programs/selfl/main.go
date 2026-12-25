package main

import (
	"fmt"

	"selfl/lib"
)

type S struct{ n int }

func (s *S) Double() *S  { return &S{s.n * 2} }
func (s *S) Key() string { return fmt.Sprint("k", s.n) }

type V struct{ s string }

func (v V) With(s string) V { return V{v.s + s} }
func (v V) Get() string     { return v.s }

func main() {
	s := &S{7}
	var p lib.Keyed[*S] = s
	fmt.Println(p.Key(), p.Double().Key(), p.Double().n, lib.Twice(&S{1}).Key())
	var a any = p
	_, ok := a.(lib.Keyed[*S])
	back, same := a.(*S)
	fmt.Println(ok, same, back == s)
	a = &S{9}
	k, ok := a.(lib.Keyed[*S])
	fmt.Println(ok)
	if ok {
		fmt.Println(k.Double().Key())
	}
	fmt.Println(lib.Last(p, p.Double()).Key())

	var v lib.Pairing[V, string] = V{"a"}
	fmt.Println(v.With("b").Get())
}
