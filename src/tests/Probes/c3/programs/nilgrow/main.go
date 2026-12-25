package main

import (
	"fmt"
	"slices"
)

type pair [2]int
type cell struct{ at [2]int }

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("nil", func() any { var s [][2]int; s = slices.Grow(s, 4)[:2]; s[0][1] = 5; return s[0][1] })
	try("nil cap", func() any { var s [][2]int; return cap(slices.Grow(s, 5)) })
	try("nil then append", func() any { var s [][2]int; s = append(slices.Grow(s, 4), [2]int{1, 2}); return s })
	try("nil then append, reslice", func() any {
		var s [][2]int
		s = append(slices.Grow(s, 4), [2]int{1, 2})[:3]
		s[2][1] = 5
		return s
	})
	try("empty literal", func() any { s := slices.Grow([][2]int{}, 4)[:2]; s[0][1] = 5; return s })
	try("make", func() any { s := slices.Grow(make([][2]int, 0), 4)[:2]; s[0][1] = 5; return s })
	try("named", func() any { var s []pair; s = slices.Grow(s, 4)[:2]; s[0][1] = 5; return s })
	try("struct", func() any { var s []cell; s = slices.Grow(s, 4)[:2]; s[0].at[1] = 5; return s })
	try("make cap", func() any { s := make([][2]int, 0, 4)[:2]; s[0][1] = 5; return s })
}
