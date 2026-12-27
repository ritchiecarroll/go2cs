package genlib

type List[T any] []T

type Dict[K comparable, V any] map[K]V

type Grid[T any] [][2]T

type Base struct{ N int }
