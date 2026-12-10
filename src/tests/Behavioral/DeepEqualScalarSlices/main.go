// reflect.DeepEqual over slices of scalar kinds: the shapes DeepEqual compares without
// a reflect.Value per element. Each line must match go run under the JIT and under a
// Native AOT publish of this program.
package main

import (
	"fmt"
	"math"
	"reflect"
)

type MyInt int

// FS is a defined slice type over an admitted element.
type FS []float64

func main() {
	nan := math.NaN()

	fmt.Println("1 []string:", reflect.DeepEqual([]string{"a", "b"}, []string{"a", "b"}), reflect.DeepEqual([]string{"a"}, []string{"b"}))
	fmt.Println("2 []float64:", reflect.DeepEqual([]float64{1.5, 2}, []float64{1.5, 2}), reflect.DeepEqual([]float64{nan}, []float64{nan}))
	shared := []float64{nan}
	fmt.Println("3 []float64 NaN, one backing:", reflect.DeepEqual(shared, shared))
	fmt.Println("4 []complex128:", reflect.DeepEqual([]complex128{1 + 2i}, []complex128{1 + 2i}), reflect.DeepEqual([]complex128{complex(nan, 0)}, []complex128{complex(nan, 0)}))
	fmt.Println("5 [][2]int:", reflect.DeepEqual([][2]int{{1, 2}, {3, 4}}, [][2]int{{1, 2}, {3, 4}}), reflect.DeepEqual([][2]int{{1, 2}}, [][2]int{{1, 3}}))
	fmt.Println("6 []MyInt:", reflect.DeepEqual([]MyInt{1, 2}, []MyInt{1, 2}), reflect.DeepEqual([]MyInt{1}, []MyInt{2}))
	h1 := map[string][]string{"k": {"a", "b"}, "j": {"c"}}
	h2 := map[string][]string{"j": {"c"}, "k": {"a", "b"}}
	fmt.Println("7 map[string][]string:", reflect.DeepEqual(h1, h2))
	fmt.Println("8 bool int8 uint8 int16 uint16:",
		reflect.DeepEqual([]bool{true, false}, []bool{true, false}),
		reflect.DeepEqual([]int8{-1}, []int8{-1}),
		reflect.DeepEqual([]uint8{255}, []uint8{255}),
		reflect.DeepEqual([]int16{-2}, []int16{-2}),
		reflect.DeepEqual([]uint16{2}, []uint16{3}))
	fmt.Println("9 int32 uint32 int64 uint64 int uint uintptr:",
		reflect.DeepEqual([]int32{1}, []int32{1}),
		reflect.DeepEqual([]uint32{1}, []uint32{1}),
		reflect.DeepEqual([]int64{-9}, []int64{-9}),
		reflect.DeepEqual([]uint64{9}, []uint64{8}),
		reflect.DeepEqual([]int{7}, []int{7}),
		reflect.DeepEqual([]uint{7}, []uint{7}),
		reflect.DeepEqual([]uintptr{3}, []uintptr{3}))
	fmt.Println("10 float32 complex64:",
		reflect.DeepEqual([]float32{0.5}, []float32{0.5}),
		reflect.DeepEqual([]float32{float32(nan)}, []float32{float32(nan)}),
		reflect.DeepEqual([]complex64{1i}, []complex64{1i}))
	fmt.Println("11 [2][]float64 and [][]byte:",
		reflect.DeepEqual([2][]float64{{1}, {2}}, [2][]float64{{1}, {2}}),
		reflect.DeepEqual([][]byte{[]byte("ab"), nil}, [][]byte{[]byte("ab"), nil}),
		reflect.DeepEqual([][]byte{nil}, [][]byte{{}}))
	fmt.Println("12 nil and empty:", reflect.DeepEqual([]string(nil), []string{}), reflect.DeepEqual([]int{}, []int{}))
	fmt.Println("13 defined []float64:", reflect.DeepEqual(FS{1, 2}, FS{1, 2}), reflect.DeepEqual(FS{nan}, FS{nan}))
	inner := []float64{nan}
	fmt.Println("14 [][]float64 one inner backing, NaN:", reflect.DeepEqual([][]float64{inner}, [][]float64{inner}), reflect.DeepEqual([][]float64{{nan}}, [][]float64{{nan}}))
}
