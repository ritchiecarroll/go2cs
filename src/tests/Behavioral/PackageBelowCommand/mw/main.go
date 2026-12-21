// A command whose directory holds packages of the module.
package main

import (
	"fmt"

	"PackageBelowCommand/mw/sub"
)

func main() { fmt.Println(sub.Greet("from the command")) }
