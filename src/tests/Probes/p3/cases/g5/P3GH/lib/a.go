package lib

import "P3GH/one/stats"

// This file binds the name stats to one/stats and adds no record that names it.
func Level() int { return stats.Value() + 1 }
