// Package plain lies beside the package above, and imports only that one, under its own name.
package plain

import memory "ParentNamedAsChild/discovery/cached"

// Name answers a value the package above holds.
func Name() string {
	s := memory.New()
	s.Put("k", "plain")

	return s.Get("k") + memory.Item{Key: "a", Value: "b"}.Get("a")
}
