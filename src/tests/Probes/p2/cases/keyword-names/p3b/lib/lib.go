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

type Holds struct{ Gate }
type Named Holds
type NamedGen[T any] struct {
	Gate
	V T
}
type OverNamed struct{ *Named }

func Use(g Gate) string { return g.Name() + " " + g.lock() + " " + g.seal() }
func Is(v any) string {
	if g, ok := v.(Gate); ok {
		return "is " + Use(g)
	}
	return "is not"
}
