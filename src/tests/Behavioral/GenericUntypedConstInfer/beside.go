package main

import (
	"fmt"
	"slices"
)

// An untyped constant, or an untyped bool, beside an any: Go infers any for T and boxes the constant at its default type.
// And an operation over integer constants beside a float, `7/2` in a []float64, which Go evaluates over integers.

func laterOf[T any](a, b T) T          { return b }
func only[T any](b T) T                { return b }
func lastOf[T any](b ...T) T           { return b[len(b)-1] }
func pairOf[K, V any](k K, v V) (K, V) { return k, v }

type anyInt int

const anyThree = 3
const anyHalf = 2.5

func showBoxed(v any) { fmt.Printf("%T %v\n", v, v) }

func beside() {
	besideMore()
	showBoxed(laterOf(any(1), 1+2))
	showBoxed(laterOf(any(1), 3))
	showBoxed(laterOf(any(1), anyThree))
	showBoxed(laterOf(any(1), anyThree+1))
	showBoxed(laterOf(any(1), -anyThree))
	showBoxed(laterOf(any(1), -(1 + 2)))
	showBoxed(laterOf(any(1), (1 + 2)))
	showBoxed(laterOf(any(1), 1.5*2))
	showBoxed(laterOf(any(1), 7/2))
	showBoxed(laterOf(any(1), 'a'+1))
	showBoxed(laterOf(any(1), 1<<3))
	showBoxed(laterOf(any(1), "a"+"b"))
	showBoxed(laterOf(any(1), "a"))
	showBoxed(laterOf(any(1), 1 < 2))
	showBoxed(laterOf(any(1), true))
	showBoxed(laterOf(any(1), anyHalf*2))
	showBoxed(laterOf(any(1), 1i*2))
	showBoxed(laterOf[any](1, 1+2))
	showBoxed(laterOf(1+2, any(1)))
	showBoxed(only[any](1 + 2))
	showBoxed(only(1 + 2))
	showBoxed(only('a' + 1))
	showBoxed(only(1.5 * 2))
	showBoxed(lastOf(any(1), 2, 1+2))
	showBoxed(lastOf[any](1+2, 7/2))
	k, v := pairOf[any, any](1+2, "x"+"y")
	showBoxed(k)
	showBoxed(v)
	fmt.Println(slices.Contains([]float64{3}, 7/2))
	fmt.Println(slices.Contains([]float64{3}, 1+2))
	fmt.Println(slices.Index([]float64{3, 4.5}, 9/2.0))
	fmt.Println(slices.Contains([]anyInt{3}, 1+2))
	fmt.Println(slices.Contains([]uint8{98}, 'a'+1))
	fmt.Println(slices.Contains([]any{3, 'b'}, 1+2), slices.Contains([]any{3, 'b'}, 'a'+1), slices.Contains([]any{"ab"}, "a"+"b"))
	fmt.Println(slices.Index([]int64{1, 8}, 1<<3), slices.Contains([]uint{5}, anyThree+2), slices.Contains([]float32{1.5}, 3/2.0))
	s := append([]any{}, 1+2, anyThree+1, 'a'+1, 7/2.0)
	fmt.Printf("%T %T %T %T\n", s[0], s[1], s[2], s[3])
	fmt.Println(laterOf(any(1), 1+2) == any(3), max(1+2, 2.5), laterOf(2.5, 1+2), laterOf(1+2, 2.5))
}

type anyWide interface{}

type anyFlag bool

func storeIn[K comparable, V any](m map[K]V, k K, v V) V { m[k] = v; return m[k] }

func sameAs[T comparable](a, b T) bool { return a == b }

func besideMore() {
	fmt.Println(slices.Contains([]int{3}, 7/2), slices.Contains([]int{3}, 1+2), slices.Contains([]int32{98}, 'a'+1), slices.Contains([]rune{98}, 'a'+1))
	fmt.Println(slices.Contains([]int64{3}, 1+2), slices.Contains([]int64{3}, 7%4), slices.Contains([]complex128{3}, 1+2), slices.Contains([]complex128{2i}, 1i*2))
	fmt.Println(slices.Contains([]float64{4.5}, 7/2+1.5), slices.Contains([]float64{3}, 7%4), slices.Contains([]float32{3}, 7/2), slices.Contains([]float64{98}, 'a'+1))
	fmt.Println(slices.Contains([]float64{1}, 5&3), slices.Contains([]float64{5}, anyThree+2), slices.Contains([]float64{1}, anyThree/2), slices.Contains([]float64{-3}, -(7/2)))
	fmt.Println(slices.Contains([]any{"ab", true}, "ab"), slices.Contains([]any{"ab", true}, true), slices.Contains([]any{"ab", true}, 1 < 2), slices.Contains([]any{3, 2.5}, 3), slices.Contains([]any{3, 2.5}, anyHalf))
	fmt.Println(slices.Contains([]anyWide{3, 2.5}, 1+2), slices.Index([]anyFlag{false, true}, 1 < 2), slices.Contains([]bool{true}, 1 < 2))
	n := 4
	showBoxed(laterOf(any(1), n > 2))
	showBoxed(laterOf(anyWide(1), 1+2))
	showBoxed(storeIn(map[string]any{}, "a"+"b", 1+2))
	showBoxed(storeIn(map[any]any{}, 1+2, 'a'+1))
	showBoxed(storeIn(map[float64]float64{}, 7/2, 9/2))
	fmt.Println(sameAs(any(3), 1+2), sameAs(1+2, any(3)), sameAs(any(int32(98)), 'a'+1), sameAs(any(true), n > 2), sameAs(2.5, 5/2.0), sameAs(float32(2), 5/2))
	p := new(any)
	*p = laterOf(*p, 2*3)
	showBoxed(*p)
	showBoxed(func() any { return laterOf(any(nil), 10-3) }())
}
