package depot

import "P3EH/depot/parts"

// An embedded struct of a subpackage, one method overridden by value and one by pointer.
type bin struct {
	parts.Base
	calls int
}

func (d bin) Name() string { return "depot over " + d.Base.Name() }
func (d *bin) Size() int   { d.calls++; return 100 + d.Base.Size() }

func New(n string) parts.Named { return &bin{Base: parts.Base{N: n}} }

func Direct() (string, int, string, int) {
	d := &bin{Base: parts.Base{N: "x"}}
	d.Rename("yz")
	n := d.Name()
	s := d.Size()
	var v parts.Named = d
	return n, s, v.Name(), v.Size() + d.calls
}
