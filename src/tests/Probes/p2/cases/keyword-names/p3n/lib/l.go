package lib

type Gate interface {
	Title() string
	lock() string
}
type Locker interface{ lock() string }
type Titler interface{ Title() string }
type HoldsLocker struct{ Locker }
type HoldsTitler struct{ Titler }
type Door struct{ N string }

func (d Door) Title() string { return d.N }
func (d Door) lock() string  { return d.N + ".lock" }
func (d Door) More() string  { return "more" }

type Wide interface {
	Gate
	More() string
}
type HoldsWide struct{ Wide }

func Use(g Gate) string { return g.Title() + " " + g.lock() }
