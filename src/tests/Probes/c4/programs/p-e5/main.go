package main

import "fmt"

type Floats []float64
type Temp float64
type Temps []Temp
type Ints []int64
type Cs []complex128
type F32 []float32

func show(v any) { fmt.Printf("%T %v\n", v, v) }

func main() {
	n := 1
	_ = n
	show(append(Temps{}, 3/2))
	show(append([]float64{}, 3/2))
	show(append([]Temp{}, 3/2))
}
