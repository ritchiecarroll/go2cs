package lib

type D struct {
	Kind string
	N    int
}

type C struct{ D }

type B struct{ Tag string }

func (b B) Kind() string { return "B:" + b.Tag }

// A.Kind is B's method, one down; the field is two down, in another embed.
type A struct {
	B
	C
}

func NewA() A { return A{B{"t"}, C{D{"f", 1}}} }

type Kinder interface{ Kind() string }

func Show(k Kinder) string { return "show(" + k.Kind() + ")" }
