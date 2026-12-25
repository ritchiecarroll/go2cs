package lib

import (
	"fmt"

	"P3GN/one/stats"
)

// This file binds the name stats to one/stats, and its method names a type of it.
func Level() int { return stats.Value() + 1 }

type tagger struct{ h stats.Handler }

func (t tagger) with(h stats.Handler) (stats.Handler, bool) { return h, t.h == nil }

func A() {
	h, first := tagger{}.with(stats.Tagged("a"))
	fmt.Println("a:", h.Tag(), first)
}
