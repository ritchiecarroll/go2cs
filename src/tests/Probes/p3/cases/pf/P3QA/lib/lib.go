package lib

type Inner struct {
	Kind string
	N    int
}

// S declares a method Kind over the promoted field Kind.
type S struct {
	Inner
	ID int
}

func (s S) Kind() string { return "S:" + s.Inner.Kind }

func NewS(k string) S { return S{Inner{k, 3}, 7} }

// P declares a pointer-receiver method Name over a promoted field Name, through a pointer embed.
type Named struct {
	Name string
	Seq  int
}

type P struct {
	*Named
	Tag string
}

func (p *P) Name() string { return "P:" + p.Named.Name }

func NewP(n string) *P { return &P{&Named{n, 5}, "t"} }

type G[T any] struct {
	Inner
	V T
}

func (g G[T]) Kind() string { return "G:" + g.Inner.Kind }

type Kinder interface{ Kind() string }

func Show(k Kinder) string { return "show(" + k.Kind() + ")" }
