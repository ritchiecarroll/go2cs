package lib

type Gate interface {
	Name() string
	lock() string
}

// Big has Gate's methods and one more.
type Big interface {
	Gate
	More() string
}

type Locker interface{ lock() string }
type Namer interface{ Name() string }

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }
func (d Door) More() string { return d.N + ".more" }

type Key struct{ N string }

func (k Key) lock() string { return k.N + ".key" }

type Holds struct{ Gate }
type Named Holds
type HoldsBig struct{ Big }
type NamedBig HoldsBig
type HoldsLocker struct{ Locker }
type NamedLocker HoldsLocker
type HoldsNamer struct{ Namer }

func Use(g Gate) string { return g.Name() + " " + g.lock() }
func UseBig(b Big) string { return b.Name() + " " + b.lock() + " " + b.More() }
func Ask(v any) string {
	if g, ok := v.(Gate); ok {
		return g.Name() + " " + g.lock()
	}
	return "no"
}
func AskBig(v any) string {
	if b, ok := v.(Big); ok {
		return b.Name() + " " + b.lock() + " " + b.More()
	}
	return "no"
}
