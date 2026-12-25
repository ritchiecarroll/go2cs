package lib

import "fmt"

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ s []S }

func (h *Holder[S]) All() string {
	r := ""
	for _, x := range h.s {
		r += x.Label() + ";"
	}
	return r
}

func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
	for _, x := range s {
		if x.Size() > 0 {
			h.s = append(h.s, x)
		}
	}
	return h
}

// Rehold calls a function under its own constraint and returns its result.
func Rehold[S Both](s ...S) *Holder[S] { return Hold(s...) }

// Boxed hides the type's name.
func Boxed[S Both](s ...S) any { return Rehold(s...) }

// Wide has a method that returns the narrower type, and Shelf holds one.
type Wide[S Both] struct{ s []S }

func NewWide[S Both](s ...S) *Wide[S] { return &Wide[S]{s} }

func (w *Wide[S]) Narrow() *Holder[S] { return Hold(w.s...) }

func (w *Wide[S]) Sum() (n int) {
	for _, x := range w.s {
		n += x.Size()
	}
	return n
}

type Shelf[S Both] struct {
	H     Holder[S]
	Named map[string]*Holder[S]
}

func NewShelf[S Both](s ...S) Shelf[S] {
	h := Hold(s...)
	return Shelf[S]{H: *h, Named: map[string]*Holder[S]{"first": h}}
}

func (s Shelf[S]) Get(k string) *Holder[S] { return s.Named[k] }

// Item is the library's own type, used by pointer inside the library too.
type Item struct{ N int }

func (i *Item) Label() string { return fmt.Sprint("item", i.N) }
func (i *Item) Size() int     { return i.N }

func Items() any { return Hold(&Item{1}, &Item{2}) }

func Direct() *Holder[*Item] { return &Holder[*Item]{s: []*Item{{7}}} }

// Unexported pieces behind an exported function.
type inner interface{ Size() int }

type pile[S inner] struct{ s []S }

func (p pile[S]) total() (n int) {
	for _, x := range p.s {
		n += x.Size()
	}
	return n
}

func Total[S Both](s ...S) (int, any) {
	p := pile[S]{s}
	return p.total(), p
}

func IsPile[S Both](x any) bool { _, ok := x.(pile[S]); return ok }
