package main

import (
	"fmt"

	"P3GC/mk"
)

// No file imports two/stats; a.go imports one/stats under the same name.
var keep = mk.NewGauge()
var shared = mk.Shared()
var table = map[string]any{"g": mk.NewGauge()}

func second() {
	g := mk.NewGauge()
	list := []any{g, keep}
	fn := func() any { return mk.Rec() }
	fmt.Println(keep.V, shared.T, g.V, len(list), len(table), fn().(fmt.Stringer))
}
