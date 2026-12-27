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
}
