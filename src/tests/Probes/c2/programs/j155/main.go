package main

import (
	"fmt"
	"slices"
)

func second[T any](a, b T) T         { return b }
func one[T any](b T) T               { return b }
func tail[T any](b ...T) T           { return b[len(b)-1] }
func pair[K, V any](k K, v V) (K, V) { return k, v }

type myInt int

const c = 3
const f = 2.5

func show(v any) { fmt.Printf("%T %v\n", v, v) }

func main() {
	more()
	show(second(any(1), 1+2))
	show(second(any(1), 3))
	show(second(any(1), c))
	show(second(any(1), c+1))
	show(second(any(1), -c))
	show(second(any(1), -(1 + 2)))
	show(second(any(1), (1 + 2)))
	show(second(any(1), 1.5*2))
	show(second(any(1), 7/2))
	show(second(any(1), 'a'+1))
	show(second(any(1), 1<<3))
	show(second(any(1), "a"+"b"))
	show(second(any(1), "a"))
	show(second(any(1), 1 < 2))
	show(second(any(1), true))
	show(second(any(1), f*2))
	show(second(any(1), 1i*2))
	show(second[any](1, 1+2))
	show(second(1+2, any(1)))
	show(one[any](1 + 2))
	show(one(1 + 2))
	show(one('a' + 1))
	show(one(1.5 * 2))
	show(tail(any(1), 2, 1+2))
	show(tail[any](1+2, 7/2))
	k, v := pair[any, any](1+2, "x"+"y")
	show(k)
	show(v)
	fmt.Println(slices.Contains([]float64{3}, 7/2))
	fmt.Println(slices.Contains([]float64{3}, 1+2))
	fmt.Println(slices.Index([]float64{3, 4.5}, 9/2.0))
	fmt.Println(slices.Contains([]myInt{3}, 1+2))
	fmt.Println(slices.Contains([]uint8{98}, 'a'+1))
	fmt.Println(slices.Contains([]any{3, 'b'}, 1+2), slices.Contains([]any{3, 'b'}, 'a'+1), slices.Contains([]any{"ab"}, "a"+"b"))
	fmt.Println(slices.Index([]int64{1, 8}, 1<<3), slices.Contains([]uint{5}, c+2), slices.Contains([]float32{1.5}, 3/2.0))
	s := append([]any{}, 1+2, c+1, 'a'+1, 7/2.0)
	fmt.Printf("%T %T %T %T\n", s[0], s[1], s[2], s[3])
	fmt.Println(second(any(1), 1+2) == any(3), max(1+2, 2.5), second(2.5, 1+2), second(1+2, 2.5))
}
