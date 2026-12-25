package main

import (
	"fmt"
	"math"
	"time"
)

type Cell[T any] struct{ V T }

func cp[T any](x Cell[T]) {
	m := map[string]Cell[T]{}
	m["k"] = x
	y := m["k"]
	z := y
	fmt.Println(z.V, len(m))
}
func fill(n int) time.Duration {
	t := time.Now()
	m := map[float64]int{}
	for range n {
		m[math.NaN()] = 1
	}
	return time.Since(t)
}
func main() {
	var x, y, u, v, p, q any
	{
		type C = int32
		type D1 = int32
		x, u, p = struct{ C }{}, struct{ F C }{}, struct{ D1 }{}
	}
	{
		type C = uint32
		type D2 = uint32
		y, v, q = struct{ C }{}, struct{ F C }{}, struct{ D2 }{}
	}
	fmt.Println(x == y, u == v, p == q)
	c := Cell[[2]int]{V: [2]int{1, 2}}
	m := map[string]Cell[[2]int]{}
	m["k"] = c
	d := m["k"]
	d.V[0] = 9
	fmt.Println(c, m["k"], d)
	cp(c)
	println(fill(20000).Milliseconds(), fill(40000).Milliseconds(), fill(80000).Milliseconds())
}
