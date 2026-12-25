package main

import (
	"fmt"

	"DefinedMapAliasParenDeref/lib"
)

type Sizer interface{ Len() int }

func main() {
	var t Table
	t.Add("a")
	var s Sizer = t
	fmt.Println(s.Len(), t.Rows, Current, started)
	var h Host
	h.Bump()
	fmt.Println(h.n, TI{4}.Twice(), Deep{5}.Get(), impl{6}.Val())
	var n lib.Namer = lib.Item{ID: 7}
	fmt.Println(n.Name(), lib.Meta{V: 8}.String(), lib.Count())
	var st fmt.Stringer = lib.Meta{V: 9}
	fmt.Println(st)
}
