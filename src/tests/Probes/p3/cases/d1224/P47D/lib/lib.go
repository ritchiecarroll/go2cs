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

func Use(g Gate) string { return g.Name() + " " + g.lock() }
