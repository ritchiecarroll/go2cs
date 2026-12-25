// Package more is a second dot-imported package.
package more

var Level, Depth = 1, 2

var Names = []string{"m"}

func State() (int, int, []string) { return Level, Depth, Names }
