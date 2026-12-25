package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

// Local answers a type of its own, as an any.
func Local[S Labeler](x S) any {
	type box struct {
		v S
		s string
	}
	return box{x, x.Label()}
}

func IsLocal[S Labeler](x S, a any) bool { return Local(x) == a }

func Wider[S Both](x S) any { _ = x.Size(); return Local(x) }

func WiderIs[S Both](x S, a any) bool { return Local(x) == a }

type Spelled interface {
	Label() string
	Size() int
}

func Other[S Spelled](x S) any { return Local(x) }

// A cell of a channel, a func and a map over the type.
type Holder[S Labeler] struct{ L []S }

func (h Holder[S]) First() string { return h.L[0].Label() }

func Chan[S Both](x S) any {
	c := make(chan Holder[S], 1)
	c <- Holder[S]{[]S{x}}
	return c
}

func Func[S Both](x S) any { return func() Holder[S] { return Holder[S]{[]S{x}} } }

func Nested[S Both](x S) any { return map[string][]*Holder[S]{"k": {{[]S{x}}}} }

type Alias[S Labeler] = Holder[S]

func ViaAlias[S Both](x S) any { return Alias[S]{[]S{x}} }
