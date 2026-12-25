package lib

type Labeler interface{ Label() string }
type Both interface {
	Labeler
	Size() int
}
type Holder[S Labeler] struct{ V S }

func (h Holder[S]) Text() string { return h.V.Label() }
