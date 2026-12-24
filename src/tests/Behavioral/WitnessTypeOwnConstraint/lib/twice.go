package lib

// Sender declares Send as main's own interfaces do, for a constraint over both packages (main's twiceforms.go).
type Sender interface {
	Send(to string, words ...string) (int, error)
	Len() int
}

// Labeled and Marked each declare Mark; Stamped has it from both, and Seal calls it through its own witness.
type Labeled interface {
	Mark() string
	Label() string
}

type Marked interface {
	Mark() string
	Size() int
}

type Stamped interface {
	Labeled
	Marked
}

type Seal[S Stamped] struct{ S S }

func (s Seal[S]) Text() string { return s.S.Mark() + s.S.Label() }

// Sealed asks for the same constraint and names the type.
func Sealed[S Stamped](s S) *Seal[S] { return &Seal[S]{s} }
