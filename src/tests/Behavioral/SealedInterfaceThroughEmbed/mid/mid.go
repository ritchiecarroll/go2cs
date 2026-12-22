// Package mid asks about lib's interface, and has a type of its own that meets it.
package mid

import "SealedInterfaceThroughEmbed/lib"

type Mid struct{ lib.V }

func IsSealed(value any) bool {
	_, ok := value.(lib.Sealed)
	return ok
}
