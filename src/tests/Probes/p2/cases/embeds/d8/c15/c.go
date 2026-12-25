// Package c15 is one shape.
package c15

import (
	"example.com/probe/lib"
	"fmt"
)

type Valuer struct{ lib.Valuer }
type Doc struct{ *Valuer }
type VDoc struct{ Valuer }

func Run() string {
	d := Doc{&Valuer{lib.V{3}}}
	v := VDoc{Valuer{lib.V{4}}}
	var i lib.Valuer = d
	var j lib.Valuer = &v
	_, ok := any(d).(lib.Valuer)
	f, g := d.Value, v.HasValue
	return fmt.Sprint(f(), g(), d.Value(), d.HasValue(), v.Value(), i.Value(), j.Value(), ok)
}
