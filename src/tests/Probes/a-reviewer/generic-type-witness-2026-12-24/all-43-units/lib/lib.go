// Generic types over a constraint with methods, and generic functions whose own constraint asks for more.
package lib

import "fmt"

type Labeler interface{ Label() string }
type Sizer interface{ Size() int }

type Both interface {
	Labeler
	Size() int
}

type Three interface {
	Both
	Name() string
}

type Holder[S Labeler] struct{ S []S }
type Sized[S Sizer] struct{ V S }

type Pair[A Labeler, B Sizer] struct {
	A A
	B B
}

func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
	for _, v := range s {
		if v.Size() > 0 {
			h.S = append(h.S, v)
		}
	}
	return h
}

func Same[S Labeler](s ...S) *Holder[S] { return &Holder[S]{S: s} }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.S {
		t += v.Label()
	}
	return t
}

func (h Holder[S]) Len() int { return len(h.S) }

func Show[S Labeler](h *Holder[S]) string { return fmt.Sprint(len(h.S), h.Text()) }

func Size1[S Both](v S) Sized[S]     { return Sized[S]{v} }
func (z Sized[S]) Total() int        { return z.V.Size() }
func SizeOnly[S Sizer](v S) Sized[S] { return Sized[S]{v} }

func MakePair[A Both, B Both](a A, b B) Pair[A, B] { return Pair[A, B]{a, b} }
func (p Pair[A, B]) String() string                { return p.A.Label() + fmt.Sprint(p.B.Size()) }

func Deep[S Three](s ...S) *Holder[S] { return Hold(s...) }

func Inline[S interface {
	Labeler
	Size() int
}](s ...S) *Holder[S] {
	return &Holder[S]{S: s}
}

func Inline2[S interface{ Label() string }](s ...S) *Holder[S] { return Same(s...) }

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
	for _, v := range h.S {
		out.S = append(out.S, f(v))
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

type Lab2 interface{ Label() string }

type Both2 interface {
	Size() int
	Label() string
}

func Bridge[S Lab2](s ...S) *Holder[S]   { return &Holder[S]{S: s} }
func Bridge2[S Both2](s ...S) *Holder[S] { return Hold(s...) }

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
		h.S = append(h.S, v)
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

func InPlace[S interface{ Label() string }](s ...S) *Holder[S] { return &Holder[S]{S: s} }

func InPlace2[S interface {
	Label() string
	Size() int
}](s ...S) (*Holder[S], Sized[S]) {
	return Hold(s...), Size1(s[0])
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
		out.S = append(out.S, n.H.S...)
	}
	return out
}

type narrow interface{ Label() string }

type wide interface {
	narrow
	Size() int
}

type pile[S narrow] struct{ s []S }

func (p *pile[S]) text() string {
	t := ""
	for _, v := range p.s {
		t += v.Label() + "."
	}
	return t
}

func Total[S Both](s ...S) string {
	p := &pile[S]{s: s}
	var x any = p
	_, ok := x.(*pile[S])
	return fmt.Sprint(p.text(), ok)
}

func Total2[S wide](s ...S) string {
	p := pile[S]{s}
	return p.text() + fmt.Sprint(s[0].Size())
}

func total3[S Both](s ...S) *pile[S] { return &pile[S]{s} }

func Total3[S Three](s ...S) string { return total3(s...).text() + s[0].Name() }

type hidden struct{ n int }

type deep interface {
	Label() string
	peer() hidden
	Peer(h hidden) hidden
}

type deep2 interface {
	Label() string
	Other(h *hidden) *hidden
}

type bothDeep interface {
	Both
	deep
	deep2
}

type stack[S deep] struct{ s []S }
type stack2[S deep2] struct{ s []S }

func Deepest[S bothDeep](s ...S) int {
	st := stack[S]{s}
	st2 := &stack2[S]{s}
	n := 0
	for i, v := range st.s {
		n += v.Peer(v.peer()).n + st2.s[i].Other(&hidden{1}).n
	}
	return n
}

type DT string

func (d DT) Label() string           { return string(d) }
func (d DT) Size() int               { return len(d) }
func (d DT) peer() hidden            { return hidden{len(d)} }
func (d DT) Peer(h hidden) hidden    { return hidden{h.n * 2} }
func (d DT) Other(h *hidden) *hidden { return &hidden{h.n + 10} }

type Ptr[T any] interface {
	*T
	Both
}

func Fresh[T any, P Ptr[T]](n int) *Holder[P] {
	h := &Holder[P]{}
	for i := 0; i < n; i++ {
		h.S = append(h.S, P(new(T)))
	}
	return h
}

type Cell[T any, P Ptr[T]] struct {
	H *Holder[P]
	V T
}

func NewCell[T any, P Ptr[T]](v T) *Cell[T, P] {
	c := &Cell[T, P]{V: v}
	c.H = Hold(P(&c.V))
	return c
}

func (c *Cell[T, P]) Text() string { return c.H.Text() + fmt.Sprint(P(&c.V).Size()) }

type Iface[S Both] interface {
	Get() *Holder[S]
	Put(z Sized[S]) Pair[S, S]
}

type impl[S Both] struct{ v S }

func (i impl[S]) Get() *Holder[S]           { return Hold(i.v) }
func (i impl[S]) Put(z Sized[S]) Pair[S, S] { return MakePair(i.v, z.V) }
func NewIface[S Both](v S) Iface[S]         { return impl[S]{v} }
