package main

import (
	"fmt"
	"math"
	"time"
)

func fill(n int) time.Duration {
	t := time.Now()
	m := map[float64]int{}
	for range n {
		m[math.NaN()] = 1
	}
	if len(m) != n {
		fmt.Println("len", len(m))
	}
	return time.Since(t)
}
func fillAny(n int) time.Duration {
	t := time.Now()
	m := map[any]int{}
	for range n {
		m[math.NaN()] = 1
	}
	return time.Since(t)
}
func main() {
	fmt.Println(fill(20000) > 3*time.Second, fill(200000) > 3*time.Second)
	println(fill(20000).Milliseconds(), fill(40000).Milliseconds(), fillAny(20000).Milliseconds(), fillAny(40000).Milliseconds())
}
