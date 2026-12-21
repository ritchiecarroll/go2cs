// A package below a command's directory is named by its import path, as its importers spell it: mw is a command,
// and mw/sub and mw/sub/deep are packages of this module that this program and the command import.
package main

import (
	"fmt"

	"PackageBelowCommand/mw/sub"
	"PackageBelowCommand/mw/sub/deep"
)

func main() {
	fmt.Println(sub.Greet("below a command"), deep.Depth())
	var c sub.Counter
	c.Add(3)
	fmt.Println(c.N, deep.Twice(c))
}
