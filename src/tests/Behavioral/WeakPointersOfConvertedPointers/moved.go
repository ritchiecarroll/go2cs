package main

import (
	"fmt"
	"runtime"
	"unsafe"
	"weak"
)

type entry struct {
	name string
	list []int
}
type table struct {
	n    int
	rows [4]entry
	text [4][2]string
}

func at[T any](p unsafe.Pointer, n int) *T { return (*T)(unsafe.Add(p, n)) }

// How many of the pointers from `f` are equal to the one from `g` with the same number, and how many to one with another number;
// and the same for a map's keys and for weak pointers.
func meet[T any](what string, f, g func(i int) *T) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(what, "panic", r)
		}
	}()
	var equal, keyed, weakly [2]int
	for i := range 4 {
		p := f(i)
		m, w := map[*T]int{p: 1}, map[weak.Pointer[T]]int{weak.Make(p): 1}
		for j := range 4 {
			k := 1
			if i == j {
				k = 0
			}
			q := g(j)
			if p == q {
				equal[k]++
			}
			keyed[k] += m[q]
			weakly[k] += w[weak.Make(q)]
		}
		runtime.KeepAlive(p)
	}
	fmt.Println(what, equal, keyed, weakly)
}

// A pointer that was moved to its place from another element is the pointer that was made there, and two places of one array are
// not one because the pointers to them were made from the array. A struct's is five bytes in; no pointer here is to the start of
// an object, from which go2cs does not find a place inside a string.
func movedPointers() {
	const size = int(unsafe.Sizeof(entry{}))
	s := make([]entry, 5)
	t := new(table)
	h := make([][2]string, 5)
	meet("slice, from 1 and 4", func(i int) *byte { return at[byte](unsafe.Pointer(&s[1]), i*size+5) }, func(i int) *byte { return at[byte](unsafe.Pointer(&s[4]), (i-3)*size+5) })
	meet("slice, there and from 3", func(i int) *byte { return at[byte](unsafe.Pointer(&s[i+1]), 5) }, func(i int) *byte { return at[byte](unsafe.Pointer(&s[3]), (i-2)*size+5) })
	meet("array, from 1 and 3", func(i int) *byte { return at[byte](unsafe.Pointer(&t.rows[1]), (i-1)*size+5) }, func(i int) *byte { return at[byte](unsafe.Pointer(&t.rows[3]), (i-3)*size+5) })
	meet("array, from it and from 2", func(i int) *byte { return at[byte](unsafe.Pointer(&t.rows), i*size+5) }, func(i int) *byte { return at[byte](unsafe.Pointer(&t.rows[2]), (i-2)*size+5) })
	meet("array of arrays", func(i int) *byte { return at[byte](unsafe.Pointer(&t.text), i*32+5) }, func(i int) *byte { return at[byte](unsafe.Pointer(&t.text), i*32+5) })
	meet("array of arrays, there", func(i int) *byte { return at[byte](unsafe.Pointer(&t.text[i]), 0) }, func(i int) *byte { return at[byte](unsafe.Pointer(&t.text[1]), (i-1)*32) })
	meet("slice of arrays", func(i int) *byte { return at[byte](unsafe.Pointer(&h[1]), i*32) }, func(i int) *byte { return at[byte](unsafe.Pointer(&h[i+1]), 0) })
	runtime.KeepAlive(s)
	runtime.KeepAlive(t)
	runtime.KeepAlive(h)
}
