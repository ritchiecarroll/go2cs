package main

import (
	"fmt"
	"math"
	"sort"
)

type blanky struct {
	A int
	_ int
	B string
	_ [2]float64
}

func main() {
	// Deleting every key while ranging: each key is seen once, the map ends empty.
	m := map[int]int{}
	for i := 0; i < 100; i++ {
		m[i] = i
	}
	seen := 0
	for k := range m {
		delete(m, k)
		seen++
	}
	fmt.Println("delete during range:", seen, len(m))

	// Deleting OTHER keys during range: a deleted key not yet reached is never produced.
	m2 := map[int]bool{1: true, 2: true, 3: true, 4: true}
	produced := 0
	for k := range m2 {
		produced++
		for j := range m2 {
			if j != k {
				delete(m2, j)
			}
		}
	}
	fmt.Println("delete others:", produced, len(m2))

	// Inserting during range terminates.
	m3 := map[int]int{0: 0}
	steps := 0
	for k := range m3 {
		steps++
		if k < 50 {
			m3[k+100] = k
		}
		if steps > 10000 {
			break
		}
	}
	fmt.Println("insert during range terminates:", steps <= 10000, len(m3) >= 1)

	// clear during range stops producing.
	m4 := map[int]int{1: 1, 2: 2, 3: 3}
	got := 0
	for range m4 {
		got++
		clear(m4)
	}
	fmt.Println("clear during range:", got, len(m4))

	// NaN keys: never found, deleted only by clear, each ranged.
	nan := math.NaN()
	mf := map[float64]int{}
	mf[nan] = 1
	mf[nan] = 2
	mf[1] = 3
	delete(mf, nan)
	n := 0
	sum := 0
	for k, v := range mf {
		if k != k {
			n++
		}
		sum += v
	}
	_, ok := mf[nan]
	fmt.Println("NaN keys:", len(mf), n, sum, ok)
	clear(mf)
	fmt.Println("after clear:", len(mf))

	// Blank fields are ignored by ==.
	a, b := blanky{A: 1, B: "x"}, blanky{A: 1, B: "x"}
	fmt.Println("blank fields ==:", a == b, any(a) == any(b), [1]blanky{a} == [1]blanky{b})
	mb := map[blanky]int{a: 1}
	fmt.Println("blank-field key:", mb[b])

	// min and max with NaN, and signed zero.
	fmt.Println(min(1.0, nan), max(nan, 2.0), min(0.0, math.Copysign(0, -1)), max(math.Copysign(0, -1), 0.0))
	fmt.Println(math.Signbit(min(0.0, math.Copysign(0, -1))), math.Signbit(max(math.Copysign(0, -1), 0.0)))

	// Map of slices shares backing until reassigned.
	ms := map[string][]int{"a": {1, 2, 3}}
	s := ms["a"]
	s[0] = 9
	fmt.Println(ms["a"])

	// Sorted keys print deterministically.
	mk := map[string]int{"b": 2, "a": 1, "c": 3}
	keys := make([]string, 0, len(mk))
	for k := range mk {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(keys, mk)
}
