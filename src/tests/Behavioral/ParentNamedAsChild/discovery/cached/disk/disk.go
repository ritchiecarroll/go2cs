// Package disk lies beside the package below, and imports only that one.
package disk

import "ParentNamedAsChild/discovery/cached/memory"

// Open makes a store that holds one value.
func Open() *memory.Store {
	s := memory.New()
	s.Put("k", "disk")

	return s
}
