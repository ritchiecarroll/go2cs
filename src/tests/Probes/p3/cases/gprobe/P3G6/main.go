// Review probe (control): two instantiations of another package's generic struct asserted to one interface
// through the struct's OWN methods, by pointer and by value.
package main

import (
	"fmt"

	"go2cs/P3G6/lib"
)

type lener interface{ Len() int }
type labeler interface{ Label() string }

func main() {
	var a lib.Guarded[string, int]
	var b lib.Guarded[string, int64]
	a.Add("k", 1)
	b.Add("k", 2)
	b.Add("j", 2)
	var x lener = &a
	var y lener = &b
	fmt.Println("01", x.Len(), y.Len())
	var p labeler = lib.Stamp[int]{Tag: 1}
	var q labeler = lib.Stamp[string]{Tag: "t"}
	fmt.Println("02", p.Label(), q.Label())
}
