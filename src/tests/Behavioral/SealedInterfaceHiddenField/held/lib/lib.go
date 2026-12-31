package lib

import "fmt"

type I interface{ m() string }
type impl interface{ m() string }
type a struct{ s string }

func (x a) m() string { return "a." + x.s }

type T struct{ impl } // hidden interface field

func NewT(s string) T { return T{a{s}} }

func CallM(i I) string { return i.m() }

type J[E any] interface{ g() E }
type Box[E any] struct{ V E }

func (b Box[E]) g() E       { return b.V }
func (b *Box[E]) m() string { return fmt.Sprint("box ", b.V) }
func CallG[E any](j J[E]) E { return j.g() }
func F[X I](x X) string     { return x.m() }

type getter[T any] interface{ get() T }
type Getter[T any] interface{ get() T }
type gv[T any] struct{ v T }

func (g gv[T]) get() T { return g.v }

type H[T any] struct{ getter[T] }

func NewH[T any](v T) H[T]     { return H[T]{gv[T]{v}} }
func Get[T any](g Getter[T]) T { return g.get() }
