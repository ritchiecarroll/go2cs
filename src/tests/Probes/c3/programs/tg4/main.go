package main

import "fmt"

type Both interface {
	Who() string
	Tag() string
}
type all struct{ s string }

func (a *all) Who() string { return "FIELD " + a.s }
func (a *all) Tag() string { return "FIELDTAG " + a.s }

type M struct{ s string }

func (m *M) Who() string { return "M.Who " + m.s }
func (m *M) Tag() string { return "M.Tag " + m.s }

type V struct{ s string }

func (m V) Who() string { return "V.Who " + m.s }
func (m V) Tag() string { return "V.Tag " + m.s }

type X struct{ n int }

func (x X) Num() int { return x.n }

func show(b Both) { fmt.Println(b.Who(), b.Tag()) }

type Q struct{ *M }
type U[E any] struct {
	*Q
	X
	Both Both
	e    E
}

func main() { u := U[int]{Q: &Q{&M{"m"}}, Both: &all{"f"}}; show(&u); show(u) }
