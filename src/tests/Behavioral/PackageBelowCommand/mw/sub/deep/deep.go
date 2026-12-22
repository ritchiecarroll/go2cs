package deep

import "PackageBelowCommand/mw/sub"

// Depth is two levels below the command.
func Depth() int { return 2 }

// Twice reads a type of the package one level up.
func Twice(c sub.Counter) int { return c.N * 2 }
