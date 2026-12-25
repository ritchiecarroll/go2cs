package lib

type K struct{ Kind string }

// A10 promotes the field Kind.
type A10 struct {
	K
	N10 int
}

type A14 struct{ Name string }

type AD14 A14
