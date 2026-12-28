package mid

import "PromotedInterfaceDepth/lib"

type d0 struct{}

func (d0) Speak() string { return "mid" }

type d1 struct{ d0 }
type d2 struct{ d1 }
type d3 struct{ d2 }
type A struct {
	lib.Wrap
	d2
}
type B struct {
	*lib.Hid
	d3
	N int
}
