package lib

// Sealed has a method that no other package can name.
type Sealed interface {
	seal() string
	Open() string
}

// Box has both methods from the interface it embeds, and Case has them one embed further down.
type Box struct{ Sealed }

type Case struct {
	Box
	Label string
}

// Stamp declares both.
type Stamp struct{ N int }

func (s Stamp) seal() string { return "stamp" }
func (s Stamp) Open() string { return "open stamp" }

// Wax declares them on its pointer.
type Wax struct{ N int }

func (w *Wax) seal() string { w.N++; return "wax" }
func (w *Wax) Open() string { return "open wax" }

// SealOf calls the method that Go selects.
func SealOf(s Sealed) string { return s.seal() + ", " + s.Open() }

// SealIn asks for it at run time.
func SealIn(v any) string {
	if s, ok := v.(Sealed); ok {
		return SealOf(s)
	}
	return "none"
}

// SealAs calls it through a constraint.
func SealAs[T Sealed](s T) string { return s.seal() + ", " + s.Open() }
