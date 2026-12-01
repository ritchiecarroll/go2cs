package main

import "fmt"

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

func kind(v any) string {
	switch v.(type) {
	case [2]int:
		return "two"
	case [3]int:
		return "three"
	case []int:
		return "slice"
	}
	return "other"
}

func main() {
	fmt.Println(asSlice[int]([0]int{}), asSlice[int]([1]int{7}), asSlice[string]([2]string{"a", "b"}), asSlice[int]([3]int{1, 2, 3}), asSlice[int]([4]int{}) == nil)
	fmt.Println(kind([2]int{}), kind([3]int{}), kind([]int{1}), kind([4]int{}))
}
