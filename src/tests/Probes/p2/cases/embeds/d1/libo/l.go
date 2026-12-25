package libo

type hidden struct{ n int }

// Opaque has a method whose result other packages cannot name.
type Opaque interface {
	State() hidden
	Label() string
}

type opaque struct{}

func (opaque) State() hidden { return hidden{5} }
func (opaque) Label() string { return "opaque" }

type Box struct{ Opaque }

func NewBox() Box { return Box{opaque{}} }
