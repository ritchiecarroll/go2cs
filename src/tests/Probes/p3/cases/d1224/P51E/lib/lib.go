package lib

type Gate interface {
	Name() string
	lock() string
}

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }

type Holds struct{ Gate }
type Named Holds

// Other is a second interface with the hidden method.
type Other interface{ lock() string }

type Key struct{ N string }

func (k Key) lock() string { return k.N + ".key" }

// Locker is a struct with the hidden method.
type Locker struct{ N string }

func (l Locker) lock() string { return l.N + ".locker" }

type Namer interface{ Name() string }
type HoldsNamer struct{ Namer }
type HoldsOther struct{ Other }

func Use(g Gate) string { return g.Name() + " " + g.lock() }
func Ask(v any) string {
	if g, ok := v.(Gate); ok {
		return g.Name() + " " + g.lock()
	}
	return "no"
}
