package lib

type A10 struct{ Name string }

type A14 struct {
	Kind string
	R14  int
}

// AD14 has A14's field Kind.
type AD14 A14
