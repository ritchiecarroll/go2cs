package chunks

type Meta struct{ N int }

func Of(ns ...int) []Meta {
	var ms []Meta
	for _, n := range ns {
		ms = append(ms, Meta{n})
	}
	return ms
}
