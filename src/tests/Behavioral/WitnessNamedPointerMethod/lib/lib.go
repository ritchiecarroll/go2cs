package lib

// Marker is implemented on a pointer receiver by the callers' element types.
type Marker interface{ Mark() string }

// MarkerPtr is the pointer-method idiom spelled as a NAMED generic constraint:
// P is *T and has T's pointer-receiver methods.
type MarkerPtr[T any] interface {
	*T
	Marker
}

// Values marks each element through its address, so every write lands in xs.
func Values[T any, P MarkerPtr[T]](xs []T) []string {
	out := make([]string, 0, len(xs))
	for i := range xs {
		var p P = &xs[i]
		var m Marker = p
		out = append(out, m.Mark())
	}
	return out
}

type values[T any, P MarkerPtr[T]] []T

func (vs values[T, P]) marks() (out []string) {
	for i := range vs {
		var p P = &vs[i]
		out = append(out, p.Mark())
	}
	return
}

// Marks reaches the unexported generic type with the same constraint.
func Marks[T any, P MarkerPtr[T]](xs []T) []string { return values[T, P](xs).marks() }

// First is the inline spelling of the same idiom, the control. Its method is
// reached through Marker: the inline spelling erases P to its pointer.
func First[T any, P interface {
	*T
	Marker
}](xs []T) string {
	var p P = &xs[0]
	var m Marker = p
	return m.Mark()
}
