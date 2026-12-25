// Imports named any, slice, array and channel, used beside the words themselves.
package main

import (
	"fmt"

	"in1/any"
	"in1/array"
	"in1/channel"
	"in1/plain"
	"in1/slice"
)

type holder struct {
	a any.T
	s slice.List
	c chan channel.T
	r [2]array.T
	i interface{}
}

func each(vs ...interface{}) (n int) {
	for range vs {
		n++
	}
	return
}

func main() {
	h := holder{a: any.New(1), s: slice.List{slice.New(2), slice.Default}, c: make(chan channel.T, 1), r: [2]array.T{array.New(3), {N: 4}}}
	h.c <- channel.New(5)
	h.i = h.a
	fmt.Println("01", h.a.Twice(), slice.Sum(h.s...), (<-h.c).N, array.Sum(h.r[:]...), h.i)
	fmt.Println("02", any.Name, slice.Name, array.Name, channel.Name, plain.Name)
	xs := []interface{}{any.Default, slice.Default, 3, "s"}
	fmt.Println("03", len(xs), each(xs...), xs[0] == interface{}(any.T{N: 7}), xs[1] == interface{}(any.T{N: 7}))
	m := map[string][]slice.T{"k": {slice.New(8)}}
	m["k"] = append(m["k"], slice.T{N: 9})
	fmt.Println("04", len(m["k"]), slice.Sum(m["k"]...))
	var arr [3]int
	sl := arr[1:]
	sl[0] = plain.New(6).Twice()
	ch := make(chan int, 1)
	ch <- len(sl)
	fmt.Println("05", arr, <-ch, cap(sl))
	f := func(v interface{}) string {
		switch t := v.(type) {
		case any.T:
			return "any.T"
		case slice.T:
			return "slice.T"
		case []array.T:
			return fmt.Sprint("arrays ", len(t))
		case chan channel.T:
			return "chan"
		}
		return "other"
	}
	fmt.Println("06", f(h.a), f(slice.Default), f(h.r[:]), f(h.c), f(plain.Default))
	fmt.Printf("07 %T %T %T %T %v %v\n", h.a, h.s, h.r, h.c, h.s, h.r)
}
