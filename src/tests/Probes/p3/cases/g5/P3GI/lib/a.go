package lib

import (
	"fmt"

	"P3GI/mk"
	"P3GI/one/stats"
)

// This file binds the name stats to one/stats and adds no record that names it.
func Level() int { return stats.Value() + 1 }

type keeper struct{ mk.OneHolder }

// A reads a promoted method whose result is a type of one/stats, and a value of it as its interface.
func A() {
	k := keeper{mk.OneHolder{T: "kept"}}
	var h stats.Handler = stats.Tagged("direct")
	fmt.Println("a:", k.H().Tag(), h.Tag())
}
