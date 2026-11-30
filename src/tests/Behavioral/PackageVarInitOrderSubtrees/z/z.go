// Package z has no imports of its own.
package z

import "fmt"

// V reports when z's variables are initialized.
var V = trace("z")

func trace(s string) string {
	fmt.Println(s, "var")
	return s
}

func init() { fmt.Println("init z") }
