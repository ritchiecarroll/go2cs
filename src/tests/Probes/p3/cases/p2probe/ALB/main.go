// P3 probe B: every binding site of the class B shape, expected refused.
package main

import (
	"fmt"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type ptrInHolder struct{ *lib.PtrIn }

type deepHolder struct{ *lib.Deep2 }

func use(f func() int) int { return f() }

func ret(pi ptrInHolder) func() int { return pi.Read }

func main() {
	pi := ptrInHolder{lib.NewPtrIn()}
	a := pi.Read
	b := use(pi.Read)
	c := (pi.Read)
	defer pi.Show()
	go pi.Show()
	fs := []func() int{pi.Read}
	m := map[string]func() int{"r": pi.Read}
	dh := deepHolder{lib.NewDeep2()}
	dt := dh.Total
	fmt.Println(a(), b, c(), fs[0](), m["r"](), ret(pi)(), dt())
}
