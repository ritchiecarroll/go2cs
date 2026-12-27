// Package ask asserts what it is given to wide's interfaces.
package ask

import (
	"SealedInterfaceBesideOwnMethod/emb"
	"SealedInterfaceBesideOwnMethod/wide"
)

func Count(v any) (int, bool) {
	if c, ok := v.(wide.Counter); ok {
		return c.Count(), true
	}

	return 0, false
}

func IsOther(v any) bool {
	_, ok := v.(wide.Other)
	return ok
}

func CallCounter(v any) string {
	if c, ok := v.(wide.Counter); ok {
		return emb.Call(c)
	}

	return "no Counter"
}
