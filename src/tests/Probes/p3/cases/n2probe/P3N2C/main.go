package main

import (
	"fmt"

	"P3N2C/lib"
)

func gen[T any](v T) T { return v }

func two[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

type box[T any] struct{ v T }

type list[T any] []T

type obj struct{ fs []func() int }

func adder(n int) func() func() int { return func() func() int { return func() int { return n + 1 } } }

func main() {
	fs := []func() int{func() int { return 1 }, func() int { return 2 }}
	m := map[string]func(int) int{"k": func(n int) int { return n * 2 }}
	mat := [][]func() string{{func() string { return "a" }}, {func() string { return "b" }}}
	o := obj{fs}
	hs := []func() func() int{adder(4)}

	fmt.Println((gen[int])(9), (two[string, int])("k", 1), (fs[0])(), (m["k"])(21))
	fmt.Println((lib.Gen[string])("s"), (lib.Fs[0])(), (mat[1][0])(), (o.fs[1])())
	fmt.Println(((fs[1]))(), (hs[0])()(), (gen[func() int])(fs[0])())
	fmt.Println((box[int])(box[int]{3}).v, (list[int])([]int{4, 5}), len((list[string])(nil)))

	c := make(chan int)
	go func() { c <- (gen[int])(7) }()
	fmt.Println(<-c)

	func() {
		defer (m["k"])(1)
		defer (gen[int])(2)
		defer fmt.Println("deferred", (fs[1])())
	}()
	done := make(chan bool)
	go (lib.Gen[func()])(func() { done <- true })()
	<-done
	go (fs[0])()
	fmt.Println("end")
}
