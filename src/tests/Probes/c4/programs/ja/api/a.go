package api

type Shape interface {
	Area() int
	Name() string
	seal()
}
