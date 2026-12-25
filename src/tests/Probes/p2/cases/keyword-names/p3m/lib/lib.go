package lib

type Gate interface {
	Name() string
	lock() string
}

func Use(g Gate) string { return g.Name() + " " + g.lock() }

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }
func (d Door) More() string { return "more" }

type Key struct{}

func (Key) lock() string { return "k.key" }

type Big interface {
	Gate
	More() string
}

type HoldsBig struct{ Big }
type NamedBig HoldsBig
type Holds struct{ Gate }

type Locker interface{ lock() string }
type Namer interface{ Name() string }
type HoldsLocker struct{ Locker }
type HoldsNamer struct{ Namer }

type HoldsMore struct{ HoldsLocker }
type DefLocker HoldsLocker
type Locked struct{ Key }
