// Package mid asks about lib's interface, and has a type of its own that meets it.
package mid

import "SealedInterfaceThroughEmbed/lib"

type Mid struct{ lib.V }

// Twice has lib.V, and lib.V again one level further down, whose methods the first one hides.
type inner struct{ lib.V }
type Twice struct {
	inner
	lib.V
}

func IsSealed(value any) bool {
	_, ok := value.(lib.Sealed)
	return ok
}
