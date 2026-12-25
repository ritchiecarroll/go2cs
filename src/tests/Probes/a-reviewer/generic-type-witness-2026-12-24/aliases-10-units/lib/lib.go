// Generic aliases of a generic type, used inside generics whose own constraint asks for more.
package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Three interface {
	Both
	Name() string
}

type Holder[S Labeler] struct{ Items []S }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.Items {
		t += v.Label()
	}
	return t
}

type Pair[A Labeler, B Labeler] struct {
	First  A
	Second B
}

func (p Pair[A, B]) String() string { return p.First.Label() + "/" + p.Second.Label() }

type Tag string

func (t Tag) Label() string { return string(t) }
func (t Tag) Size() int     { return len(t) }
func (t Tag) Name() string  { return "Tag" }

type Alias[S Labeler] = Holder[S]
type Alias2[S Labeler] = Alias[S]
type PAlias[S Labeler] = *Holder[S]
type SAlias[S Labeler] = []Holder[S]
type MAlias[S Labeler] = map[string]*Holder[S]
type Tagged[S Labeler] = Pair[S, Tag]
type Swapped[A, B Labeler] = Pair[B, A]
type Twice[S Labeler] = Pair[S, S]
type BAlias[S Both] = Holder[S]
type TagAlias = Alias[Tag]

func ViaAlias[S Both](x S) any         { return &Alias[S]{Items: []S{x}} }
func ViaAliasV[S Both](x S) any        { return Alias[S]{Items: []S{x}} }
func ViaAlias2[S Both](x S) *Alias2[S] { return &Alias2[S]{Items: []S{x, x}} }
func ViaP[S Both](x S) PAlias[S]       { return &Holder[S]{Items: []S{x}} }
func ViaS[S Both](x S) any             { return SAlias[S]{{Items: []S{x}}} }
func ViaM[S Both](x S) any             { return MAlias[S]{"k": {Items: []S{x}}} }
func ViaTagged[S Both](x S) any        { return Tagged[S]{x, "t"} }
func ViaSwapped[S Both](x S) any       { return Swapped[S, Tag]{"t", x} }
func ViaTwice[S Both](x S) Twice[S]    { return Twice[S]{x, x} }
func ViaB[S Three](x S) any            { return &BAlias[S]{Items: []S{x}} }
func LabOnly[S Labeler](x S) any       { return &Alias[S]{Items: []S{x}} }
func ViaTagAlias(x Tag) any            { return &TagAlias{Items: []Tag{x}} }

func Typed[S Both](x S) (a Alias[S], p *Alias2[S], m MAlias[S]) {
	if x.Size() > 0 {
		a.Items = append(a.Items, x)
	}
	p = &a
	m = MAlias[S]{"p": p}
	return
}

func IsAlias[S Both](v any) (bool, bool, bool) {
	_, a := v.(*Alias[S])
	_, b := v.(Tagged[S])
	_, c := v.(SAlias[S])
	return a, b, c
}

func Kind[S Both](v any) string {
	switch v.(type) {
	case *Alias2[S]:
		return "holder"
	case Swapped[S, Tag]:
		return "swapped"
	case Tagged[S]:
		return "tagged"
	case MAlias[S]:
		return "map"
	}
	return "other"
}
