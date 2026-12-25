package lib

type Inner struct {
	X    int
	Kind string
}

type Mid struct{ Inner }

// Over declares a method named like the embed two down.
type Over struct {
	Mid
	ID int
}

func (o Over) Inner() string { return "Over.Inner" }

func NewOver() Over { return Over{Mid{Inner{1, "k"}}, 2} }

// S declares Kind over the promoted field.
type S struct {
	Inner
	ID int
}

func (s S) Kind() string { return "S:" + s.Inner.Kind }

func NewS(k string) S { return S{Inner{3, k}, 7} }
