package main

import (
	"fmt"
	"slices"
)

type wide interface{}

type flag bool

func keys[K comparable, V any](m map[K]V, k K, v V) V { m[k] = v; return m[k] }

func eq[T comparable](a, b T) bool { return a == b }

func more() {
	fmt.Println(slices.Contains([]int{3}, 7/2), slices.Contains([]int{3}, 1+2), slices.Contains([]int32{98}, 'a'+1), slices.Contains([]rune{98}, 'a'+1))
	fmt.Println(slices.Contains([]int64{3}, 1+2), slices.Contains([]int64{3}, 7%4), slices.Contains([]complex128{3}, 1+2), slices.Contains([]complex128{2i}, 1i*2))
	fmt.Println(slices.Contains([]float64{4.5}, 7/2+1.5), slices.Contains([]float64{3}, 7%4), slices.Contains([]float32{3}, 7/2), slices.Contains([]float64{98}, 'a'+1))
	fmt.Println(slices.Contains([]float64{1}, 5&3), slices.Contains([]float64{5}, c+2), slices.Contains([]float64{1}, c/2), slices.Contains([]float64{-3}, -(7/2)))
	fmt.Println(slices.Contains([]any{"ab", true}, "ab"), slices.Contains([]any{"ab", true}, true), slices.Contains([]any{"ab", true}, 1 < 2), slices.Contains([]any{3, 2.5}, 3), slices.Contains([]any{3, 2.5}, f))
	fmt.Println(slices.Contains([]wide{3, 2.5}, 1+2), slices.Index([]flag{false, true}, 1 < 2), slices.Contains([]bool{true}, 1 < 2))
	n := 4
	show(second(any(1), n > 2))
	show(second(wide(1), 1+2))
	show(keys(map[string]any{}, "a"+"b", 1+2))
	show(keys(map[any]any{}, 1+2, 'a'+1))
	show(keys(map[float64]float64{}, 7/2, 9/2))
	fmt.Println(eq(any(3), 1+2), eq(1+2, any(3)), eq(any(int32(98)), 'a'+1), eq(any(true), n > 2), eq(2.5, 5/2.0), eq(float32(2), 5/2))
	p := new(any)
	*p = second(*p, 2*3)
	show(*p)
	show(func() any { return second(any(nil), 10-3) }())
}
