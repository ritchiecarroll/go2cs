// The type and its constraints.
package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ Items []S }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.Items {
		t += v.Label()
	}
	return t
}
