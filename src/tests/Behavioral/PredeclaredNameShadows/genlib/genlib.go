package genlib

type List[T any] []T

type Dict[K comparable, V any] map[K]V

type Grid[T any] [][2]T

type Base struct{ N int }

// The type argument is a map's value here, so an elided element is a map and its key a value.
type AnyBuckets[T any] []map[any]T

type Buckets[T any] []map[int]T

type Counts[T any] []map[int]int
