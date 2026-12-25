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
	show(append(Floats{}, 1.5, 3/2))
	show(append(Floats{}, 3/2, 1.5))
}
