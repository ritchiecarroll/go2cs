package lib

type Gate interface {
	Title() string
	lock() string
}
type Locker interface{ lock() string }
type Titler interface{ Title() string }

type Door struct{ N string }

func (d Door) Title() string { return d.N }
func (d Door) lock() string  { return d.N + ".lock" }

type HoldsLocker struct{ Locker }
type HoldsTitler struct{ Titler }
type Holds struct{ Gate }

func Use(g Gate) string         { return g.Title() + " " + g.lock() }
func UseLocker(l Locker) string { return l.lock() }
