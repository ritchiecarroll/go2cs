package main

import "fmt"

// Go's array length is part of the array's type, so [2]T and [3]T are distinct type-switch labels.
// opentelemetry's attribute.AsSlice switches over [0]T..[3]T exactly so.
func asSlice[T comparable](v any) []T {
	switch a := v.(type) {
	case [0]T:
		return []T{}
	case [1]T:
		return []T{a[0]}
	case [2]T:
		return []T{a[0], a[1]}
	case [3]T:
		return []T{a[0], a[1], a[2]}
	}

	return nil
}

// Labels with no binding, a slice label beside them, and a two-type label.
func kind(v any) string {
	switch v.(type) {
	case [2]int:
		return "two"
	case [3]int:
		return "three"
	case []int:
		return "slice"
	case [4]int, [5]int:
		return "four or five"
	}

	return "other"
}

func main() {
	fmt.Println(asSlice[int]([0]int{}), asSlice[int]([1]int{7}), asSlice[string]([2]string{"a", "b"}), asSlice[int]([3]int{1, 2, 3}), asSlice[int]([4]int{}) == nil)
	fmt.Println(kind([2]int{}), kind([3]int{}), kind([]int{1}), kind([4]int{}), kind([5]int{}), kind([6]int{}))
}
