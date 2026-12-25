package lib

func Id[T any](v T) T { return v }

func First[T ~int](v T) T {
	p := Id(&struct{ V T }{v})
	return p.V
}

func Pair[V any, K comparable](k K, v V) struct {
	A K
	B V
} {
	return struct {
		A K
		B V
	}{k, v}
}

func Hold[T any](v T) *struct{ V T } { return Id(&struct{ V T }{v}) }
