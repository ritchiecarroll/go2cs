// TypeParamArraySlice slices a value whose type is a type parameter with an array core type (T ~[2]int). The slice
// shares the array it was taken from, as it does for a plain array variable, so a write through the slice is seen
// in the variable and the variable's caller keeps its own copy.
package main

import "fmt"

type pair [2]int

type trio [3]int

// a[1:] on a parameter: the write through the slice reaches a, and len/cap count from index 1.
func tail[T ~[2]int](a T) []int {
	s := a[1:]
	s[0] += 10
	return []int{a[0], a[1], len(s), cap(s)}
}

// a[:] on a parameter of a three-element core type.
func whole[T ~[3]int](a T) []int {
	s := a[:]
	s[2] = 7
	return []int{a[2], len(s), cap(s)}
}

// The bounded and three-index forms.
func window[T ~[3]int](a T) []int {
	s := a[1:2]
	f := a[0:1:2]
	s[0] = 40
	f = append(f, 50)
	return []int{a[0], a[1], a[2], len(s), cap(s), len(f), cap(f)}
}

// A local variable of the type parameter, sliced and filled through the slice.
func fill[T ~[3]int]() T {
	var x T
	s := x[:]
	for i := range s {
		s[i] = i + 1
	}
	return x
}

// Bounds held in variables.
func span[T ~[3]int](a T, lo, hi int) []int {
	s := a[lo:hi]
	s[0] = 60
	t := a[lo:]
	return []int{a[lo], len(s), cap(s), len(t)}
}

// The three-index form on a type-parameter SLICE: append within the capacity writes the shared element.
// The appended value is an untyped constant, which takes the element type from S's core type.
func clip[S ~[]int](s S) S {
	t := s[0:1:2]
	t = append(t, 70)
	return s
}

// A constant expression or a string constant appended to a type-parameter slice takes the element type too.
func grow[S ~[]int](s S) S {
	const k = 4
	return append(s, 1<<3, k+1, (2), -k)
}

func words[S ~[]string](s S) S { return append(s, "p", "q") }

func main() {
	p := pair{1, 2}
	fmt.Println("tail pair:", tail(p), p)
	q := [2]int{3, 4}
	fmt.Println("tail [2]int:", tail(q), q)

	t := trio{1, 2, 3}
	fmt.Println("whole trio:", whole(t), t)
	fmt.Println("window trio:", window(t), t)
	fmt.Println("window [3]int:", window([3]int{5, 6, 7}))

	fmt.Println("span trio:", span(t, 1, 3), t)
	fmt.Println("span [3]int:", span([3]int{1, 2, 3}, 1, 3))
	fmt.Println("clip []int:", clip([]int{1, 2, 3}))
	fmt.Println("grow []int:", grow([]int{0}))
	fmt.Println("words []string:", words([]string{"a"}))

	fmt.Println("fill trio:", fill[trio]())
	fmt.Println("fill [3]int:", fill[[3]int]())
}
