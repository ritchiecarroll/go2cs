package main

import (
	"fmt"
	"math"
)

// Go's == on an array compares its elements with each element type's own ==, so an array holding a NaN is unequal
// to itself and to its copy, and a map keyed by such an array never finds the key again: every assignment adds an
// entry. The same holds through a struct that holds the array, through an interface, for an array of interface
// values, and for nested arrays. The near misses below hold no NaN and compare equal (or unequal) as they always did,
// and +0 equals -0.

type point struct{ x float64 }

type holder struct{ arr [1]float64 }

type pair struct{ a, b [2]float32 }

func main() {
	nan := math.NaN()
	a := [1]float64{nan}
	b := a
	fmt.Println("[1]float64: a==a", a == a, "a==copy", a == b, "a!=a", a != a)
	fmt.Println("[2]float64:", [2]float64{1, nan} == [2]float64{1, nan})
	fmt.Println("[1]float32:", [1]float32{float32(nan)} == [1]float32{float32(nan)})
	fmt.Println("[1]complex128:", [1]complex128{complex(nan, 0)} == [1]complex128{complex(nan, 0)})
	fmt.Println("[1]complex64:", [1]complex64{complex64(complex(0, nan))} == [1]complex64{complex64(complex(0, nan))})

	pa := [1]point{{nan}}
	fmt.Println("[1]struct with a float: self", pa == pa)

	ia := [1]any{nan}
	fmt.Println("[1]any holding NaN: self", ia == ia)
	fmt.Println("array in an interface: self", any(a) == any(a))

	h := holder{a}
	fmt.Println("struct holding the array: self", h == h)

	nested := [2][1]float64{a, a}
	fmt.Println("nested array: self", nested == nested)

	p := pair{[2]float32{1, float32(nan)}, [2]float32{2, 3}}
	fmt.Println("struct of float arrays: self", p == p)

	m := map[[1]float64]int{}
	m[[1]float64{nan}] = 1
	m[[1]float64{nan}] = 2
	m[a] = 3
	_, found := m[a]
	fmt.Println("map[[1]float64] NaN keys: len", len(m), "found", found)

	mh := map[holder]int{}
	mh[h] = 1
	mh[h] = 2
	fmt.Println("map[struct holding the array] NaN keys: len", len(mh))

	// Near misses: no NaN.
	fmt.Println("near: ints", [3]int{1, 2, 3} == [3]int{1, 2, 3}, [3]int{1, 2, 3} == [3]int{1, 2, 4})
	fmt.Println("near: strings", [2]string{"a", "b"} == [2]string{"a", "b"}, [2]string{"a", "b"} == [2]string{"a", "c"})
	fmt.Println("near: floats", [2]float64{1, 2} == [2]float64{1, 2}, [1]float64{0} == [1]float64{math.Copysign(0, -1)})
	fmt.Println("near: any", [2]any{1, "x"} == [2]any{1, "x"}, [2]any{1, "x"} == [2]any{1, 2})
	fmt.Println("near: inf", [1]float64{math.Inf(1)} == [1]float64{math.Inf(1)})
	mi := map[[2]int]int{{1, 2}: 1}
	mi[[2]int{1, 2}] = 2
	mz := map[[1]float64]int{{0}: 1}
	mz[[1]float64{math.Copysign(0, -1)}] = 2
	fmt.Println("near: map keys", len(mi), mi[[2]int{1, 2}], len(mz), mz[[1]float64{0}])
}
