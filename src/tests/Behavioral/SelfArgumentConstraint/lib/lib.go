package lib

// Named's method does not name its parameter.
type Named[T any] interface{ Name() string }

// Wrap keeps x as the interface.
func Wrap[T Named[T]](x T) Named[T] { return Named[T](x) }

// All keeps every x.
func All[T Named[T]](xs ...T) (out []T, names []string) {
	for _, x := range xs {
		out = append(out, x)
		names = append(names, x.Name())
	}
	return
}
