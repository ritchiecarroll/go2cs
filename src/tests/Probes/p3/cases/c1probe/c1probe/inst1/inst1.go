package inst1

import (
	"ShapeWitnessForeignElement/elem"
	"ShapeWitnessForeignElement/shape"
)

func All(i elem.Item, o shape.Own) []string {
	items := []elem.Item{{N: "s1"}, {N: "s2"}}
	return []string{
		shape.Lit(i), shape.Lit(o),
		shape.FwdNamed(i), shape.FwdNamed(o),
		shape.Pair(i, o), shape.Pair(o, i),
		shape.Set(i, "n1"), shape.Set(o, "n2"),
		shape.ViaPtr(&i), shape.ViaPtr(&o),
		shape.Names([]*elem.Item{&i, &i}),
		shape.Loop(items), items[0].N,
	}
}

func Erased(i elem.Item) int { return shape.Erased(i) }
