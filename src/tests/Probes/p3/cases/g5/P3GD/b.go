package main

import (
	"fmt"

	"P3GD/mk"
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

type recorder interface{ Record() string }

// Records that name a type of two/stats.
func asStringer() fmt.Stringer { return mk.NewGauge() }
func asRecorder() recorder     { return mk.NewGauge() }
func third() {
	var r recorder = mk.Rec()
	fmt.Println(asStringer(), asRecorder().Record(), r.Record())
}
