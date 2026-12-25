// A type over another package's generic array type compared with the unnamed array, and converted to and from it.
package main

import (
	"fmt"

	"fc2/dep"
)

type vec dep.Vec[int]

type words dep.Vec[string]

type ownVec[T any] [3]T

func same[T comparable](v dep.Vec[T], u [3]T) bool { return v == u && u == v }

func main() {
	v, u := vec{1, 2, 3}, [3]int{1, 2, 3}
	d := dep.Vec[int]{1, 2, 3}
	fmt.Println(v == u, u == v, v != u, d == u, u == d, vec(d) == v, dep.Vec[int](v) == d, [3]int(v) == u, vec(u) == v, v == [3]int{1, 2, 4})
	w, s := words{"a", "b"}, [3]string{"a", "b", ""}
	fmt.Println(w == s, s == w, w != [3]string{}, dep.Vec[string](w).First(), same(dep.Vec[string](w), s), same(d, u), dep.Same(d, [3]int{3, 2, 1}))
	x := [3]int(v)
	x[0] = 9
	y := vec(x)
	y[1] = 8
	var z vec = u
	var t [3]int = v
	fmt.Println(v, x, y, z, t, []vec{{1}, u, {2: 3}}, map[vec]string{{1, 2, 3}: "k"}[u])
	o, ou := ownVec[int]{1, 2, 3}, [3]int{1, 2, 3}
	fmt.Println(o == ou, ou == o, ownVec[int](ou) == o, [3]int(o) == ou)
	switch u {
	case v:
		fmt.Println("case v")
	}
	switch any(v).(type) {
	case [3]int:
		fmt.Println("unnamed")
	case dep.Vec[int]:
		fmt.Println("dep")
	case vec:
		fmt.Println("vec")
	}
}
