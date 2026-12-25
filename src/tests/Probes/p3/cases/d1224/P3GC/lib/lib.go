package lib

import "fmt"

func Show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

// Wrap lifts a struct that names its own type parameter.
func Wrap[T any](v T) string { return Show(&struct{ V T }{v}) }

func Pair[T any](v T) string {
	type local struct{ L T }
	return Show(&struct{ local }{local{v}})
}

func Plain() string { return Show(&struct{ A, B int }{1, 2}) }
