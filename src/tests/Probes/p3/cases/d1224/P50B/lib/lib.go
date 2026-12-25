package lib

type Gate interface {
	Name() string
	lock() string
}

// Sealed has its hidden method from an interface with no exported name.
type inner interface{ hidden() string }
type Sealed interface {
	inner
	Open() string
}

type Door struct{ N string }

func (d Door) Name() string   { return d.N }
func (d Door) lock() string   { return d.N + ".lock" }
func (d Door) hidden() string { return d.N + ".hidden" }
func (d Door) Open() string   { return d.N + ".open" }

type Holds struct{ Gate }
type HoldsSealed struct{ Sealed }

// Wrapped reaches the interface through a field main cannot name.
type secret struct{ Gate }
type Wrapped struct{ secret }

func Use(g Gate) string { return g.Name() + " " + g.lock() }
func Ask(v any) string {
	if g, ok := v.(Gate); ok {
		return g.Name() + " " + g.lock()
	}
	return "no"
}
func AskSealed(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Open() + " " + s.hidden()
	}
	return "no"
}
func Wrap(n string) Wrapped { return Wrapped{secret{Door{n}}} }
