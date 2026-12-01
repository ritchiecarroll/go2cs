package main

import "fmt"

const tz float64 = 0
const tzf float64 = 0.0
const tc complex128 = 1
const z0 = 0.0
const f32z float32 = 0

type F float64

const nz F = 0

func main() {
	x := -tz
	y := -tzf
	var w float64 = -0
	n := -nz
	m := -f32z
	u := -(z0)
	k := +z0
	q := z0 * -1.0
	r := -z0 * -1.0
	fmt.Println(1/x, 1/y, 1/w, 1/n, 1/m, 1/u, 1/k, 1/q, 1/r)
	fmt.Println(-tc, -(tc - 1), -complex(0, 0), -complex64(tc))
	arr := [...]float64{-0.0, -tz}
	fmt.Println(1/arr[0], 1/arr[1])
	const lz = -0.0
	l1, l2 := float64(lz), float32(-0.0)
	fmt.Println(1/l1, 1/l2)
}
