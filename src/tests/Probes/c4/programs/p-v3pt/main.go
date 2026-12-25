package main

import "fmt"

type Setter[T any] interface{ *T; Set(string) }
type Item struct{ s string }

func (i *Item) Set(s string) { i.s = s }
func (i *Item) Get() string  { return i.s }

func F[T any, PT Setter[T]](s string) T { var t T; PT(&t).Set(s); return t }
func G[T any, PT interface{ *T; Set(string) }](s string) *T { p := PT(new(T)); p.Set(s); return (*T)(p) }

type SetGetter[T any] interface{ *T; Set(string); Get() string }

func H[T any, PT SetGetter[T]](s string) string { var t T; p := PT(&t); set[T, PT](p, s); return p.Get() }
func set[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

type Positioner interface{ Pos() int }
type Pn struct{ n int }

func (p *Pn) Pos() int  { return p.n }
func (p *Pn) Next() *Pn { return &Pn{p.n + 1} }

func viaIface[T any, PT interface{ *T; Next() PT; Pos() int }](p PT) int { var q Positioner = p; return q.Pos() }

type Box[S any, P interface{ *S; Get() string }] struct{ s S }

func (b Box[S, P]) Val() S { return b.s }

func main() {
	fmt.Println(F[Item]("a"), *G[Item]("b"), H[Item]("c"), viaIface(&Pn{3}))
	fmt.Println(Box[Item, *Item]{Item{"z"}}.Val())
}
