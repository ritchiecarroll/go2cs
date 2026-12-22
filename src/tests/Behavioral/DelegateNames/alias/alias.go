// Package alias imports packages under the names of C# framework types.
package alias

import (
	Exception "errors"
	Action "fmt"
	System "strings"
)

// Run declares, passes and calls funcs, and recovers from a panic, in a file whose imports hide C#'s names for each.
func Run() {
	defer func() { Action.Println("alias", recover(), System.ToUpper("x")) }()
	run := func(f func()) { f() }
	run(func() { Action.Println(Exception.New("alias")) })
	length := func(f func() int) int { return f() }
	Action.Println(length(func() int { return len(System.Fields("a b")) }))
	panic("aliased")
}
