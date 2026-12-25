package base

import "fmt"

type named = fmt.Stringer
type A struct{ named }
type mid struct{ error }
type M struct{ mid }
type G[T any] struct {
	V T
	error
}
type Two struct {
	error
	fmt.Stringer
}
