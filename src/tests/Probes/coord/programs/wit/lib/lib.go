package lib

import "fmt"

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ s []S }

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

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.s {
		t += v.Label()
	}
	return t
}

func Show[S Labeler](h *Holder[S]) string { return fmt.Sprint(len(h.s), h.Text()) }
