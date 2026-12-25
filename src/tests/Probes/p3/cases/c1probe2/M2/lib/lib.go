// P3 probe M2 library: idiom types only an importer instantiates, beside a selected function with the same parameter.
package lib

type Namer interface{ Name() string }

func Call[S any, P interface {
	*S
	Namer
}](s *S) string {
	return P(s).Name()
}

type Item struct{ N string }

func (i *Item) Name() string { return i.N }

func Local() string { return Call[Item](&Item{"local"}) }

type Box[S any, P interface {
	*S
	Namer
}] struct{ V S }

func (b Box[S, P]) Via() Namer {
	var n Namer = P(&b.V)

	return n
}

func (b *Box[S, P]) Ptr() P { return P(&b.V) }

func (b Box[S, P]) Size() int { return 1 }

func (b *Box[S, P]) Set(v S) { b.V = v }

type Vals[S any, P interface {
	*S
	Namer
}] []S

func (v Vals[S, P]) Len() int { return len(v) }

func (v Vals[S, P]) At(i int) P { return P(&v[i]) }
