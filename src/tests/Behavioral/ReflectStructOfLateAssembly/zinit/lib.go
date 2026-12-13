// Package zinit declares an unnamed struct type that only it writes, and has an init that prints, so the
// ReflectStructOfLateAssembly guard can see when it runs.
package zinit

import "fmt"

func init() {
	fmt.Println("zinit init")
}

// Make returns a value of the unnamed struct type only this package writes.
func Make() struct{ ZField int } { return struct{ ZField int }{9} }
