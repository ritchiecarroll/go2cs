package lib

type M interface{ Mark() string }



func Use[T any, P interface {
	*T
	M
}](v []T) string {
	var p P = &v[0]
	return p.Mark()
}
