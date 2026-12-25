package lib

type Decoder interface{ Decode() string }

type A struct{}

func (A) Decode() string { return "A" }
func (A) String() string { return "A!" }

type b struct{}

func (b) Decode() string { return "b" }
func (b) String() string { return "b!" }

// Tie has two of each one level down, so it has neither.
type Tie struct {
	A
	b
}

type One struct{ N int }

func (One) Decode() string { return "One" }
func (One) String() string { return "One!" }

type POne struct{ N int }

func (p *POne) Decode() string { p.N++; return "POne" }

type Deep struct{ Tie }
