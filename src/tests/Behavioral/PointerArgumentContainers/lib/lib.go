package lib

type Eq[T any] interface{ Equal(T) bool }

func Uniq[T Eq[T]](xs ...T) any {
	var out []T
	for _, x := range xs {
		dup := false
		for _, y := range out {
			dup = dup || x.Equal(y)
		}
		if !dup {
			out = append(out, x)
		}
	}
	return out
}
func Hold[T interface{ Name() string }](x T) any { return [2]any{x.Name(), &x} }
func Func[T interface{ Name() string }](x T) any { return func(T) string { return x.Name() } }

type Named interface{ Name() string }
type Outer[T Named] interface{ Out() T }

func Is[T Named](v any) bool { _, ok := v.(Outer[T]); return ok }
func Which[T Named](v any) string {
	switch v.(type) {
	case Outer[T]:
		return "outer"
	}
	return "other"
}
