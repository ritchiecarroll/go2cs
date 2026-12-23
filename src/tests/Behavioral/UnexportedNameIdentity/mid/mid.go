// Package mid is a third package, with a seal of its own.
package mid

import "UnexportedNameIdentity/lib"

// Sealer asks for this package's seal.
type Sealer interface{ seal() string }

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
