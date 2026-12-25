package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ s []S }

func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
	for _, x := range s {
		if x.Size() > 0 {
			h.s = append(h.s, x)
		}
	}
	return h
}

func (h *Holder[S]) All() string {
	r := ""
	for _, x := range h.s {
		r += x.Label() + ";"
	}
	return r
}
