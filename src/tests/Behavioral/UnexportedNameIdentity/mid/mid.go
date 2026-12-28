// Package mid is a third package, with a seal of its own.
package mid

import "UnexportedNameIdentity/lib"

// Sealer asks for this package's seal.
type Sealer interface{ seal() string }

// Sealing has lib's seal and this package's.
type Sealing interface {
	lib.Sealed
	Sealer
}

// Own has lib's seal from the interface it embeds, and its own.
type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }

// Deep has both one level further down.
type Deep struct{ Own }

// Plain has lib's alone.
type Plain struct{ lib.Sealed }

// Seal calls this package's method.
func Seal(s Sealer) string { return s.seal() }

// Ask is what an assertion finds.
func Ask(value any) string {
	if s, ok := value.(Sealer); ok {
		return s.seal()
	}
	return "no"
}

// Both has mid's seal two levels down, and lib's, which Wrapped promotes from as deep: two methods.
type sealing struct{ Tag string }

func (s sealing) seal() string { return "mid " + s.Tag }

type below struct{ sealing }
type lower struct{ below }
type Both struct {
	lower
	lib.Wrapped
}
type BothCounter struct {
	lower
	lib.WrappedCounter[int]
}

func NewBoth(tag string) Both { return Both{lower{below{sealing{tag}}}, lib.NewWrapped(tag)} }

// Direct calls mid's own.
func Direct() string {
	counter := BothCounter{lower: lower{below{sealing{"counter"}}}}
	return NewBoth("direct").seal() + ", " + counter.seal()
}
