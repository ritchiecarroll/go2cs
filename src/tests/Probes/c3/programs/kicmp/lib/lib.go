package lib

func C[T interface {
	comparable
	String() string
}](a, b T) bool {
	return a == b && a.String() == b.String()
}
