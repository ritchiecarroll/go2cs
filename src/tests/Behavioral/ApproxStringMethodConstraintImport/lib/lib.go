package lib

// A constraint with a type term and a method, declared in a library that also instantiates it
// itself, so the library records the pair and an importer must not record it again.
type Kind string

func (k Kind) String() string { return "kind:" + string(k) }

type Stringer interface {
	~string
	String() string
}

func Show[T Stringer](t T) string { return t.String() + "/" + string(t) }

var Default = Show(Kind("d"))
