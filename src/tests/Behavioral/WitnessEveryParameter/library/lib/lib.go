package lib

type Named interface{ Name() string }

type Box[S any, P interface {
	*S
	Named
}] struct{ s S }

func New[S any, P interface {
	*S
	Named
}](s S) Box[S, P] {
	return Box[S, P]{s}
}

func (b Box[S, P]) Do() string    { return P(&b.s).Name() }
func (b *Box[S, P]) Get() P       { return P(&b.s) }
func (b Box[S, P]) Twice() string { return b.Do() + b.Do() }
