package lib

import "fmt"

type Labeler interface{ Label() string }
type Sizer interface{ Size() int }
type Both interface {
	Labeler
	Sizer
}
type Wide interface {
	Label() string
	Size() int
	Name() string
}

type Holder[S Labeler] struct{ Items []S }

func (h *Holder[S]) First() string { return h.Items[0].Label() }
func (h *Holder[S]) Add(s S) *Holder[S] {
	h.Items = append(h.Items, s)
	return h
}
func (h Holder[S]) Copy() Holder[S] { return Holder[S]{append([]S{}, h.Items...)} }

type Pair[A Labeler, B Sizer] struct {
	A A
	B B
}

func (p Pair[A, B]) String() string { return fmt.Sprint(p.A.Label(), p.B.Size()) }

type Map[K comparable, V Labeler] map[K]V
type List[S Sizer] []S

func (l List[S]) Sum() (n int) {
	for _, x := range l {
		n += x.Size()
	}
	return
}

type HA[S Labeler] = Holder[S]
type HB[S Both] = Holder[S]
type PA[X Both] = Pair[X, X]
type PtrA[S Labeler] = *Holder[S]
type SliceA[S Labeler] = []Holder[S]

func Hold[S Labeler](s ...S) *Holder[S]    { return &Holder[S]{s} }
func HoldBoth[S Both](s ...S) *Holder[S]   { return &Holder[S]{s} }
func HoldWide[S Wide](s ...S) *Holder[S]   { return HoldBoth(s...) }
func HoldInline[S interface {
	Labeler
	Sizer
}](s ...S) *Holder[S] {
	return &Holder[S]{Items: s}
}
func HoldAlias[S Both](s S) HB[S]       { return HB[S]{[]S{s}} }
func MkPair[X Both](x X) Pair[X, X]     { return Pair[X, X]{x, x} }
func MkPairA[X Both](x X) PA[X]         { return PA[X]{x, x} }
func MkList[X Wide](xs ...X) List[X]    { return xs }
func MkMap[X Both](xs ...X) Map[int, X] {
	m := Map[int, X]{}
	for i, x := range xs {
		m[i] = x
	}
	return m
}
func AnyBoth[S Both](s S) any { return Holder[S]{[]S{s}} }
func AnyPtr[S Wide](s S) any  { return &Holder[S]{[]S{s}} }
func IsHolder[S Both](v any) bool {
	_, ok := v.(Holder[S])
	return ok
}
func Kind[S Both](v any) string {
	switch x := v.(type) {
	case Holder[S]:
		return "Holder " + x.Items[0].Label()
	case *Holder[S]:
		return "*Holder " + x.First()
	case Pair[S, S]:
		return "Pair " + x.String()
	case []Holder[S]:
		return fmt.Sprint("[]Holder ", len(x))
	case List[S]:
		return fmt.Sprint("List ", x.Sum())
	case Map[int, S]:
		return fmt.Sprint("Map ", len(x))
	case func(S) Holder[S]:
		return "func"
	}
	return "none"
}

type Setter[T any] interface {
	*T
	Set(string)
}
type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}
type Box[T any, PT Setter[T]] struct{ V T }

func (b *Box[T, PT]) Fill(s string) { PT(&b.V).Set(s) }
func NewBox[T any, PT SetGetter[T]](s string) (*Box[T, PT], string) {
	b := &Box[T, PT]{}
	b.Fill(s)
	return b, PT(&b.V).Get()
}
