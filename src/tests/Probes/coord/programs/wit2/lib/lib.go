package lib

import "fmt"

type Labeler interface{ Label() string }

type Sizer interface{ Size() int }

type Both interface {
	Labeler
	Sizer
}

type Holder[S Labeler] struct{ s []S }

type Sized[S Sizer] struct {
	V S
	N int
}

type Pair[S Both] struct {
	H *Holder[S]
	Z Sized[S]
}

func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
	for _, v := range s {
		if v.Size() > 0 {
			h.s = append(h.s, v)
		}
	}
	return h
}

func Same[S Labeler](s ...S) *Holder[S] { return &Holder[S]{s: s} }

// Through calls a function under the wider constraint and hands its result on.
func Through[S Both](s ...S) *Holder[S] { return Same(s...) }

func AsAny[S Both](v S) any { return Sized[S]{V: v, N: v.Size()} }

func MakePair[S Both](v S) Pair[S] { return Pair[S]{H: Hold(v), Z: Sized[S]{v, 1}} }

func (p Pair[S]) Holder() *Holder[S] { return p.H }

func (p *Pair[S]) Sized() Sized[S] { return Sized[S]{V: p.Z.V, N: 9} }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.s {
		t += v.Label()
	}
	return t
}

func (z Sized[S]) Total() int { return z.V.Size() + z.N }

func Take[S Labeler](h *Holder[S]) string { return fmt.Sprint("take ", h.Text()) }

func TakeBoth[S Both](h *Holder[S], z Sized[S]) string { return fmt.Sprint(Take(h), z.Total()) }

func Each[S Both](h *Holder[S], f func(S) bool) (n int) {
	for _, v := range h.s {
		if f(v) {
			n += v.Size()
		}
	}
	return
}

func Table[S Both](v S) map[string]*Holder[S] { return map[string]*Holder[S]{v.Label(): Same(v)} }

func Chan[S Both](v S) chan Sized[S] {
	c := make(chan Sized[S], 2)
	c <- Sized[S]{v, 2}
	return c
}

func Inline[S interface {
	Label() string
	Size() int
}](v S) *Holder[S] {
	return Same(v)
}

func Factory[S Both]() func(S) *Holder[S] { return func(v S) *Holder[S] { return Hold(v) } }

type Is[S Labeler] interface{ Text() string }

func AsIface[S Both](v S) Is[S] { return Hold(v) }
