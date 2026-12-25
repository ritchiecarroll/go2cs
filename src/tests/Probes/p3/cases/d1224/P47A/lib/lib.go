package lib

type Gate interface {
	Name() string
	lock() string
	seal() string
}

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }
func (d Door) seal() string { return d.N + ".seal" }

type PDoor struct{ N string }

func (d *PDoor) Name() string { return d.N }
func (d *PDoor) lock() string { return d.N + ".plock" }
func (d *PDoor) seal() string { return d.N + ".pseal" }

// Holds has the interface as a field; the others have Holds below them.
type Holds struct{ Gate }
type HoldsPointer struct{ *Holds }
type HoldsValue struct{ Holds }
type Three struct{ *HoldsPointer }

// Mixed has the door's own methods, beside a field.
type Mixed struct {
	Door
	Extra int
}

// Both has the interface at depth 1 and a door at depth 2: Go selects depth 1.
type Inner struct{ Door }
type Both struct {
	Gate
	Inner
}

func Use(g Gate) string { return g.Name() + " " + g.lock() + " " + g.seal() }
