// unique.Make hashes its value as a map does its key: a value that Go cannot hash panics, and many values do not share one chain.
package main

import (
	"fmt"
	"math"
	"unique"
)

type box struct {
	name string
	v    any
}

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	many()
	try("any slice", func() any { return unique.Make[any]([]int{1}).Value() })
	try("any map", func() any { return unique.Make[any](map[string]int{"a": 1}).Value() })
	try("struct with a slice", func() any { return unique.Make(box{"b", []int{2}}).Value() })
	try("array with a func", func() any { return unique.Make([1]any{func() {}}) == unique.Make([1]any{1}) })
	try("map key", func() any { m := map[any]int{}; m[[]int{1}] = 2; return len(m) })
	try("any int", func() any { return unique.Make[any](1) == unique.Make[any](1) })
	try("any kinds", func() any { return unique.Make[any](1) == unique.Make[any](int64(1)) })
	try("zeros", func() any { return unique.Make(0.0) == unique.Make(math.Copysign(0, -1)) })
	try("nan", func() any { return unique.Make(math.NaN()) == unique.Make(math.NaN()) })
	try("structs", func() any { return unique.Make(box{"x", 1.5}) == unique.Make(box{"x", 1.5}) })
	try("nil any", func() any {
		return unique.Make[any](nil) == unique.Make[any](nil) && unique.Make[any](nil).Value() == nil
	})
	try("nil any and zero", func() any { return unique.Make[any](nil) == unique.Make[any](0) })
	try("nil error", func() any { return unique.Make[error](nil).Value() == nil })
	try("nil in a struct", func() any { return unique.Make(box{"n", nil}) == unique.Make(box{name: "n"}) })
	try("nil in an array", func() any { return unique.Make([2]any{1: 1}).Value() })
}

// many makes 20,000 values twice: one handle for equal ones, and its value. With one hash for all it took minutes.
func many() {
	type pair struct {
		a int
		b string
	}
	ints, pairs := make([]unique.Handle[int], 20000), map[unique.Handle[pair]]int{}
	for i := range ints {
		ints[i] = unique.Make(i)
	}
	wrong := 0
	for i, h := range ints {
		if unique.Make(i) != h || h.Value() != i {
			wrong++
		}
		pairs[unique.Make(pair{i % 1000, fmt.Sprint(i % 10)})]++
	}
	fmt.Println(wrong, len(pairs), pairs[unique.Make(pair{7, "7"})], unique.Make("a"+fmt.Sprint(1)) == unique.Make("a1"))
}
