package main

import "fmt"

// sliceElem is otel's attribute/internal set (H's wall 8): a union that holds bool.
type sliceElem interface {
	bool | int64 | float64 | string
}

type B bool

type Flag bool

// SliceValue is otel's shape: an array of a type parameter through an interface. (otel's AsSlice, a type
// switch over [0]T, [1]T and [2]T, is a separate wall: array type-switch labels lose their length, CS8120.)
func SliceValue[T sliceElem](v []T) any {
	switch len(v) {
	case 0:
		return [0]T{}
	case 1:
		return [1]T{v[0]}
	case 2:
		return [2]T{v[0], v[1]}
	}
	return nil
}

// Equality on a type parameter whose set holds bool.
func Eq[T sliceElem](a, b T) bool { return a == b }

func Ne[T bool | int64](a, b T) bool { return a != b }

func Index[T bool | ~string](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

// A set of bool alone, and a defined bool type.
func Same[T ~bool](a, b T) bool { return a == b }

// Near miss: a union without bool keeps its operators.
func Less[T int64 | float64](a, b T) bool { return a < b }

func main() {
	v := SliceValue([]bool{true, false})
	fmt.Printf("%T %v\n", v, v)
	w := SliceValue([]string{"x"})
	fmt.Printf("%T %v\n", w, w)
	fmt.Printf("%T\n", SliceValue([]float64{}))

	fmt.Println(Eq(true, true), Eq(true, false), Eq(int64(3), 3), Eq(1.5, 2.5), Eq("a", "a"))
	fmt.Println(Ne(true, false), Ne(int64(7), 7))
	fmt.Println(Index([]bool{false, true}, true), Index([]string{"a", "b"}, "c"))
	fmt.Println(Same(B(true), B(true)), Same(Flag(false), Flag(true)), Same(true, true))
	fmt.Println(Less(int64(1), 2), Less(2.5, 1.5))
}
