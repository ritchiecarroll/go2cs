package main

import (
	"fmt"
	"io/fs"

	"DefinedMapAliasParenDeref/lib"
)

// A local defined type over a local alias of a map whose value is a foreign type.
type Modes = map[string]fs.FileMode

type modes Modes

func (m modes) dirs() int {
	n := 0
	for _, mode := range m {
		if mode.IsDir() {
			n++
		}
	}
	return n
}

func main() {
	var e lib.Export
	var w lib.Fields
	e.Set(&w, 7, fs.ModeDir|0o755)
	fmt.Println("fields:", e.Has(w, 7), e.Has(w, 8), e.Get(w, 7), e.Count(1, 0))

	a := []*lib.Named{{Name: "x"}, {Name: "y"}, {Name: "z"}}
	fmt.Println("deref:", lib.Names(&a), lib.Total(&a))

	m := modes{"a": fs.ModeDir, "b": 0}
	fmt.Println("modes:", m.dirs())
}
