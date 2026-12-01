package main

import (
	"fmt"
	"math"
	"sort"
)

func main() {
	m := map[float64]int{}
	nan := math.NaN()
	m[nan] = 1
	m[nan] = 2
	m[1] = 3
	fmt.Println(len(m))
	_, ok := m[nan]
	fmt.Println(ok)
	delete(m, nan)
	fmt.Println(len(m))
	var vals []int
	for k, v := range m {
		if k != k {
			vals = append(vals, v)
		}
	}
	sort.Ints(vals)
	fmt.Println(vals)
	fmt.Println(m)
	clear(m)
	fmt.Println(len(m))
	mi := map[any]int{nan: 1}
	mi[nan] = 2
	fmt.Println(len(mi))
}
