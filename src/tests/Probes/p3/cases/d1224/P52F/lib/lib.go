package lib

type Gate interface {
	Name() string
	lock() string
}

type Big interface {
	Gate
	More() string
}

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }
func (d Door) More() string { return d.N + ".more" }

type HoldsBig struct{ Big }
type NamedBig HoldsBig

func Use(g Gate) string { return g.Name() + " " + g.lock() }
