package lib

type locker interface{ lock() string }

type Gate interface {
	Name() string
	lock() string
}

// Wide has its hidden method from an interface it embeds.
type Wide interface {
	locker
	Name() string
}

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }

type Holds struct{ Gate }
type Named Holds
type HoldsWide struct{ Wide }
type NamedWide HoldsWide

func Use(g Gate) string     { return g.Name() + " " + g.lock() }
func UseWide(w Wide) string { return w.Name() + " " + w.lock() }
func Ask(v any) string {
	if g, ok := v.(Gate); ok {
		return g.Name() + " " + g.lock()
	}
	return "no"
}
