package lib

type Labeler interface{ Label() string }
type Both interface {
	Labeler
	Size() int
}
type Holder[S Labeler] struct{ V S }

func (h Holder[S]) Text() string { return h.V.Label() }

type Pair[A Labeler, B Both] struct {
	A A
	B B
}

func (p Pair[A, B]) Text() string { return p.A.Label() + p.B.Label() }

type Tag struct{ N int }

func (t Tag) Label() string { return "T" }
func (t Tag) Size() int     { return t.N }

type Alias[S Labeler] = Holder[S]
type Again[S Both] = Alias[S]
type Fixed = Holder[Tag]
type Swap[X Both, Y Labeler] = Pair[Y, X]
type Tagged[S Labeler] = Pair[S, Tag]
type Map[S Labeler] = map[string]*Holder[S]
type Fn[S Both] = func(S) Holder[S]

func ViaAlias[S Both](x S) any       { return Alias[S]{V: x} }
func ViaAgain[S Both](x S) any       { return Again[S]{V: x} }
func ViaSwap[S Both](x S) any        { return Swap[S, S]{A: x, B: x} }
func ViaTagged[S Both](x S) any      { return Tagged[S]{A: x, B: Tag{1}} }
func ViaMap[S Both](x S) any         { return Map[S]{"k": &Holder[S]{V: x}} }
func ViaFn[S Both](x S) any          { var f Fn[S] = func(s S) Holder[S] { return Holder[S]{V: s} }; return f }
func RetAlias[S Both](x S) *Alias[S] { return &Alias[S]{V: x} }
func Fix(t Tag) Fixed                { return Fixed{V: t} }
func Slice[S Both](x ...S) []Alias[S] {
	var r []Alias[S]
	for _, v := range x {
		r = append(r, Alias[S]{v})
	}
	return r
}
