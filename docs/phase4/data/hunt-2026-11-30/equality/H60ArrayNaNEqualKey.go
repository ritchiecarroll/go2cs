package main

import (
	"fmt"
	"math"
)

type P struct{ F float64 }

func main() {
	nan := math.NaN()
	a := [2]float64{nan, 1}
	b := a
	fmt.Println(a == a, a == b, a != b)
	s := P{nan}
	fmt.Println(s == s)
	sa := [1]P{{nan}}
	fmt.Println(sa == sa)
	f32 := [1]float32{float32(nan)}
	fmt.Println(f32 == f32)
	z := [1]float64{math.Copysign(0, -1)}
	fmt.Println(z == [1]float64{0})
	m := map[[1]float64]int{}
	m[[1]float64{nan}] = 1
	m[[1]float64{nan}] = 2
	fmt.Println(len(m))
	mz := map[[1]float64]int{}
	mz[[1]float64{0}] = 1
	mz[[1]float64{math.Copysign(0, -1)}] = 2
	fmt.Println(len(mz), mz[[1]float64{0}])
	ms := map[P]int{}
	ms[P{nan}] = 1
	ms[P{nan}] = 2
	fmt.Println(len(ms))
	var ia any = a
	fmt.Println(ia == ia)
}
