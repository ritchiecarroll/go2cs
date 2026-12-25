package lib

type Setter[T any] interface {
	*T
	Set(string)
}

func SetOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

type Conv[A any, T any] interface {
	*T
	Conv(A) A
}

func ConvOne[A any, T any, PT Conv[A, T]](p PT, a A) A { return p.Conv(a) }
