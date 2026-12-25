package main

import (
	"fmt"
	"slices"
)

type S []int
type G[T any] []T

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, e)
		}
	}()
	f()
}

func main() {
	s := S{1, 2, 3, 4, 5}
	g := G[string]{"a", "b", "c"}
	p := []int{1, 2, 3}
	fmt.Println(s[0:0] == nil, s[5:] == nil, s[0:0:0] == nil, s[5:5:5] == nil, S(nil)[0:0] == nil, S(nil)[0:0:0] == nil)
	fmt.Println(g[0:0:0] == nil, g[3:3:3] == nil, p[0:0:0] == nil, p[3:3:3] == nil, G[int](nil)[:0:0] == nil)
	i := 9
	try("s3", func() { fmt.Println(s[:2:i][0]) })
	_ = i
}

func init() {
	s := make(S, 3, 5)
	p := make([]int, 3, 5)
	n := 9
	try("a", func() { fmt.Println(s[:n]) })
	try("b", func() { fmt.Println(s[n:]) })
	try("c", func() { fmt.Println(s[n:2]) })
	try("d", func() { fmt.Println(s[0:n:4]) })
	try("e", func() { fmt.Println(s[n:2:4]) })
	try("f", func() { fmt.Println(s[0:1:n]) })
	try("g", func() { fmt.Println(p[0:1:n]) })
	try("h", func() { fmt.Println(p[0:n:4]) })
	try("i", func() { fmt.Println(p[n:2:4]) })
	try("j", func() { fmt.Println(s[n]) })
	try("k", func() { m := -1; fmt.Println(s[m]) })
	try("l", func() { m := -1; fmt.Println(s[m:]) })
	try("m", func() { m := -1; fmt.Println(s[:1:m]) })
	fmt.Printf("%T %T %T %T\n", slices.Insert(s, 1, 7, 8), slices.Clone(s[1:2:3]), slices.Delete(s, 0, 1), slices.Grow(s, 9)[:1:2])
	fmt.Printf("%T %T %T\n", slices.Concat(s, S{1}), slices.Repeat(s, 2), slices.Compact(s))
}
