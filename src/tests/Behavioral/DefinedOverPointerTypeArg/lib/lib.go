package lib

// Box is a generic struct another package defines a type over.
type Box[T any] struct {
	Val T
	Tag string
}
