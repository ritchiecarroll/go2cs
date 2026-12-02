// Package a has no imports of its own.
package a

import "fmt"

// V reports when a's variables are initialized.
var V = trace("a")

func trace(s string) string {
	fmt.Println(s, "var")
	return s
}

func init() { fmt.Println("init a") }
