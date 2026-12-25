package lib

type M interface{ Mark() string }

type MPtr[T any] interface {
	*T
	M
}

func pass(m M) string { return m.Mark() }

func Use[T any, P MPtr[T]](v []T) string {
	var p P = &v[0]
	return pass(p)
}
