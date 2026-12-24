// Package lib declares interfaces and a variable of an unnamed struct type that embeds two of them.
package lib

type Namer interface{ Name() string }

type Sizer interface{ Size() int }

type Item struct{ N int }

func (i Item) Name() string { return "lib item" }
func (i Item) Size() int    { return i.N }

var Pair = struct {
	Namer
	Sizer
}{Item{1}, Item{2}}
