package lib

type M interface{ Mark() string }

func pass(m M) string { return m.Mark() }

func Use[T any, P interface {
	*T
	M
}](v []T) string {
	var p P = &v[0]
	return pass(p)
}
