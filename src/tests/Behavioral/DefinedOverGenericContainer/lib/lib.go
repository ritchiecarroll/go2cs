// Package lib holds the generic named containers another package defines its own types over.
package lib

// List is a generic named slice.
type List[T any] []T

// First returns the first element.
func (l List[T]) First() T { return l[0] }

// Dict is a generic named map with two type parameters.
type Dict[K comparable, V any] map[K]V

// Arr is a generic named array.
type Arr[T any] [3]T

// Entry is a struct element.
type Entry struct{ N int }

// IList and IDict are defined here, over an instantiation of this package's own declaration.
type IList List[int]

type IDict Dict[string, int]
