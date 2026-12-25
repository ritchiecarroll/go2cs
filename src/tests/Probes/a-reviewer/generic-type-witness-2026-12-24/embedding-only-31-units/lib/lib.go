// Generic types over a constraint with methods, and generic functions whose own constraint asks for more.
package lib

import "fmt"

type Labeler interface{ Label() string }
type Sizer interface{ Size() int }

type Both interface {
	Labeler
	Sizer
}

type Three interface {
	Both
	Name() string
}

type Holder[S Labeler] struct{ Items []S }
type Sized[S Sizer] struct{ V S }

type Pair[A Labeler, B Sizer] struct {
	First  A
	Second B
}

func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
	for _, v := range s {
		if v.Size() > 0 {
			h.Items = append(h.Items, v)
		}
	}
	return h
}

func Same[S Labeler](s ...S) *Holder[S] { return &Holder[S]{Items: s} }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.Items {
		t += v.Label()
	}
	return t
}

func (h Holder[S]) Len() int { return len(h.Items) }

func Show[S Labeler](h *Holder[S]) string { return fmt.Sprint(len(h.Items), h.Text()) }

func Size1[S Both](v S) Sized[S]     { return Sized[S]{v} }
func (z Sized[S]) Total() int        { return z.V.Size() }
func SizeOnly[S Sizer](v S) Sized[S] { return Sized[S]{v} }

func MakePair[A Both, B Both](a A, b B) Pair[A, B] { return Pair[A, B]{a, b} }
func (p Pair[A, B]) String() string                { return p.First.Label() + fmt.Sprint(p.Second.Size()) }

func Deep[S Three](s ...S) *Holder[S] { return Hold(s...) }

func Rec1[S Both](n int, s ...S) *Holder[S] {
	if n <= 0 {
		return Hold(s...)
	}
	return Rec2(n-1, s...)
}

func Rec2[S Both](n int, s ...S) *Holder[S] {
	if n <= 0 {
		return Same(s...)
	}
	return Rec1(n-1, s...)
}

func Map[S Both, T Labeler](h *Holder[S], f func(S) T) *Holder[T] {
	out := &Holder[T]{}
	for _, v := range h.Items {
		out.Items = append(out.Items, f(v))
	}
	return out
}

type Tag string

func (t Tag) Label() string { return string(t) }
func (t Tag) Size() int     { return len(t) }
func (t Tag) Name() string  { return "Tag" }

type Alias = Holder[Tag]
type GAlias[S Both] = Holder[S]

func NewAlias(t ...Tag) *Alias       { return Hold(t...) }
func Explicit() *Holder[Tag]         { return Hold[Tag]("x", "yy") }
func NewG[S Both](s ...S) *GAlias[S] { return Hold(s...) }

type Wrap[S Both] struct {
	*Holder[S]
	Extra int
}

func NewWrap[S Both](s ...S) Wrap[S] { return Wrap[S]{Hold(s...), len(s)} }

type Texter interface{ Text() string }

type Strong[S Both] struct{ V S }

func (s Strong[S]) Weak() *Holder[S] { return Same(s.V) }
func (s Strong[S]) Z() Sized[S]      { return Sized[S]{s.V} }
func (s *Strong[S]) Both() (*Holder[S], Sized[S]) {
	return Hold(s.V, s.V), SizeOnly(s.V)
}

type Maker[S Both] interface{ Weak() *Holder[S] }

func Use[S Both](m Maker[S]) string { return Show(m.Weak()) }

func MakerOf[S Both]() func(...S) *Holder[S] { return Hold[S] }

func Each[S Both](hs []*Holder[S], f func(*Holder[S]) int) (n int) {
	for _, h := range hs {
		n += f(h)
	}
	return
}

func Group[S Both](s ...S) (map[int]*Holder[S], []Sized[S], chan *Holder[S]) {
	m := map[int]*Holder[S]{}
	var z []Sized[S]
	c := make(chan *Holder[S], len(s))
	add := func(v S) {
		h, ok := m[v.Size()]
		if !ok {
			h = &Holder[S]{}
			m[v.Size()] = h
		}
		h.Items = append(h.Items, v)
		z = append(z, Sized[S]{v})
		c <- Same(v)
	}
	for _, v := range s {
		add(v)
	}
	return m, z, c
}

func Cross[A Both, B Labeler](a A, b B) (Pair[A, A], *Holder[B], *Holder[A]) {
	return MakePair(a, a), Same(b), Hold(a)
}

func AsAny[S Both](s S) any       { return Hold(s) }
func AsTexter[S Both](s S) Texter { return Hold(s) }
func Is[S Both](v any) bool       { _, ok := v.(*Holder[S]); return ok }
func Kind[S Both](v any) string {
	switch v.(type) {
	case *Holder[S]:
		return "holder"
	case Sized[S]:
		return "sized"
	case Pair[S, S]:
		return "pair"
	}
	return "other"
}

type Node[S Both] struct {
	Next *Node[S]
	H    *Holder[S]
}

func Chain[S Both](s ...S) *Node[S] {
	var n *Node[S]
	for _, v := range s {
		n = &Node[S]{n, Hold(v)}
	}
	return n
}

func (n *Node[S]) All() *Holder[S] {
	out := &Holder[S]{}
	for ; n != nil; n = n.Next {
		out.Items = append(out.Items, n.H.Items...)
	}
	return out
}
