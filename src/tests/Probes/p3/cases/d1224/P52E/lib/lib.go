package lib

type Gate interface {
	Name() string
	lock() string
}

type Locker interface{ lock() string }
type Namer interface{ Name() string }

type Door struct{ N string }

func (d Door) Name() string { return d.N }

type Key struct{ N string }

func (k Key) lock() string { return k.N + ".key" }

type HoldsLocker struct{ Locker }
type HoldsNamer struct{ Namer }

func Use(g Gate) string { return g.Name() + " " + g.lock() }
