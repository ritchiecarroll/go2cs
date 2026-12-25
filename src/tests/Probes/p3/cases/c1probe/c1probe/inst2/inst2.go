package inst2

import (
	"ShapeWitnessForeignElement/elem"
	"ShapeWitnessForeignElement/shape"
)

func Some(i elem.Item) []string {
	return []string{shape.Lit(i), shape.FwdNamed(i), shape.Set(i, "z"), shape.ViaPtr(&i)}
}
