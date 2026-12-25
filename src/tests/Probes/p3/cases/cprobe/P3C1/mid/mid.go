// Review probe middle package: it embeds the library's types and never converts one.
package mid

import "go2cs/P3C1/lib"

type M struct{ lib.V }

type N struct {
	lib.V
	Extra int
}

type MP struct{ *lib.P }

func Ask(value any) string { return lib.Ask(value) }

func IsNode(value any) bool {
	_, ok := value.(lib.Node)
	return ok
}
