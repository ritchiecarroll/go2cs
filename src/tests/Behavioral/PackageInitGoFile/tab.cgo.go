// A Go file named like the converter's cgo bindings file (<package>.cgo.cs). This package uses no
// cgo, but the name must still never be one the converter writes itself.
package main

type Tab struct {
	Cols int
}

func (t Tab) Width() int {
	return t.Cols * 4
}
