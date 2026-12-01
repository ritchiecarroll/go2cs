package main

import (
	"fmt"
	"strconv"
)

func Gen[T any](xs ...T) <-chan T {
	c := make(chan T)
	go func() {
		for _, x := range xs {
			c <- x
		}
		close(c)
	}()
	return c
}

func Map[T, U any](in <-chan T, f func(T) U) <-chan U {
	out := make(chan U)
	go func() {
		for v := range in {
			out <- f(v)
		}
		close(out)
	}()
	return out
}

func Collect[T any](c <-chan T) []T {
	var r []T
	for v := range c {
		r = append(r, v)
	}
	return r
}

func Buf[T any](n int, v T) chan T {
	c := make(chan T, n)
	c <- v
	return c
}

func main() {
	fmt.Println(Collect(Map(Gen(1, 2, 3), func(i int) string { return strconv.Itoa(i * i) })))
	b := Buf(3, "s")
	fmt.Println(len(b), cap(b), <-b)
	var nilc chan float64
	fmt.Println(nilc == nil)
	v, ok := <-Gen[int]()
	fmt.Println(v, ok)
}
