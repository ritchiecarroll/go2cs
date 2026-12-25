package lib

type Shape interface {
	Area() int
	Name() string
	seal()
}
