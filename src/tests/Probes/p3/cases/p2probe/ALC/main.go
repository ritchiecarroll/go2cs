// P3 probe C: the class B shape in the forms the seat lets through: calls and method expressions.
package main

import (
	"fmt"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type ptrInHolder struct{ *lib.PtrIn }

type deepHolder struct{ *lib.Deep2 }

func main() {
	pi := ptrInHolder{lib.NewPtrIn()}
	pi.Bump()
	d := (pi.Read)()
	e := pi.Read()
	f := ptrInHolder.Read
	g := (*ptrInHolder).Read
	lit := func() int { return pi.Read() }
	pi.Bump()
	dh := deepHolder{lib.NewDeep2()}
	dh.Plus(4)
	fmt.Println(d, e, f(pi), g(&pi), lit(), dh.Total())

	defer func() { pi.Show() }()
}
