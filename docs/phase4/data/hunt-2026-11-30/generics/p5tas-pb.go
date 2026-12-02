package main

import "fmt"

type myInt int

type ints []int

type num interface{ ~int | ~float64 }

const k = 5

func ints1[S ~[]int](s S) S       { return append(s, 1, k, 1<<3, 'a') }
func floats[S ~[]float64](s S) S  { return append(s, 1, 2.5, k) }
func named[S ~[]myInt](s S) S     { return append(s, 7, k) }
func bytes1[S ~[]byte](s S) S     { return append(s, 'x', 65) }
func runes[S ~[]rune](s S) S      { return append(s, 'y', 66) }
func strs[S ~[]string](s S) S     { return append(s, "p", "q") }
func bools[S ~[]bool](s S) S      { return append(s, true) }
func elemTP[S ~[]E, E num](s S) S { return append(s, 1, 2) }
func anyE[S ~[]E, E any](s S, v E) S {
	return append(s, v)
}
func ifaces[S ~[]any](s S) S       { return append(s, 3, "x", nil) }
func ptrs[S ~[]*int](s S) S        { return append(s, nil) }
func mixed[S ~[]int](s S, v int) S { return append(s, v, 2, v+1) }
func spread[S ~[]int](s S, t []int) S {
	return append(append(s, t...), 9)
}
func complexes[S ~[]complex128](s S) S { return append(s, 1, 2i) }
func uints[S ~[]uint8](s S) S          { return append(s, 200) }

func main() {
	fmt.Println(ints1(ints{0}), ints1([]int{0}))
	fmt.Println(floats([]float64{0}))
	fmt.Println(named([]myInt{0}))
	fmt.Println(bytes1([]byte{'a'}), runes([]rune{'a'}))
	fmt.Println(strs([]string{"o"}), bools([]bool{false}))
	fmt.Println(elemTP([]int{0}), elemTP([]float64{0.5}))
	fmt.Println(anyE([]string{"a"}, "b"))
	fmt.Println(ifaces([]any{1}), len(ptrs([]*int{nil})))
	fmt.Println(mixed(ints{1}, 5), spread(ints{1}, []int{2, 3}))
	fmt.Println(complexes([]complex128{0}), uints([]uint8{1}))
}
