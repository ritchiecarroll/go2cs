package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	nan := math.NaN()
	s := []float64{nan}
	fmt.Println("nested shared NaN:", reflect.DeepEqual([][]float64{s}, [][]float64{s}))
	fmt.Println("array of shared NaN slices:", reflect.DeepEqual([2][]float64{s, s}, [2][]float64{s, s}))
	a := [1][1]float64{{nan}}
	fmt.Println("same array var NaN:", reflect.DeepEqual(a, a))
	x := [][1]float64{{nan}}
	fmt.Println("same outer slice of NaN arrays:", reflect.DeepEqual(x, x))
	fmt.Println("nil vs empty inner:", reflect.DeepEqual([][]int{nil}, [][]int{{}}))
	fmt.Println("negzero:", reflect.DeepEqual([]float64{0}, []float64{math.Copysign(0, -1)}))
	b := []float64{1, nan}
	fmt.Println("offset windows:", reflect.DeepEqual([][]float64{b[1:]}, [][]float64{b[1:2]}))
}
