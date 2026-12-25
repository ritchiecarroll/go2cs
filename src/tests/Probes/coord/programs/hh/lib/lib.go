package lib

type Labeler interface{ Label() string }

type Holder[S Labeler] struct{ s []S }

func Hold[S Labeler](s ...S) *Holder[S] { return &Holder[S]{s: s} }

func (h *Holder[S]) Label() string {
	r := "h("
	for _, x := range h.s {
		r += x.Label()
	}
	return r + ")"
}

type Pair[A, B Labeler] struct {
	A A
	B B
}

func (p Pair[A, B]) Label() string { return p.A.Label() + "+" + p.B.Label() }

func Nest[S Labeler](x S) Labeler { return Hold(Hold(x), Hold(x, x)) }
