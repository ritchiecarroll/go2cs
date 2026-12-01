package main

import "fmt"

// 1. FOUND B.
func runL[T any](v T) {
	type L[K any] struct{ K K }
	l := L[T]{v}
	fmt.Println(l.K)
}

func mainL() {
	type L[K any] struct {
		K K
		n int
	}
	l := L[int]{K: 4}
	l.n++
	fmt.Println(l.K, l.n)
}

// 2. A local alias of a generic anonymous struct.
func swapped[K comparable, V any](m map[K]V) int {
	type pair = struct {
		K K
		V V
	}
	var out []pair
	for k, v := range m {
		out = append(out, pair{k, v})
	}
	return len(out)
}

// 3. NIT 2.
func f4[K comparable](k K) int {
	type inner struct{ x K }
	type outer struct {
		K  int
		in inner
	}
	o := outer{K: 1, in: inner{k}}
	return o.K
}

// 4. NIT 3.
func ga[K comparable, V any](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

func gb[V any, K comparable](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

// 5. P3's FOUND: the lifted struct and the same struct spelled closed.
func pairs[K comparable, V any](k K, v V) []struct {
	Key K
	Val V
} {
	return []struct {
		Key K
		Val V
	}{{k, v}}
}

func plain(e struct {
	Key string
	Val int
}) string {
	return fmt.Sprint(e.Key, e.Val)
}

func main() {
	runL("s")
	mainL()
	fmt.Println(swapped(map[string]int{"a": 1}), f4("k"), ga("a", 1)[0].K, gb("b", 2)[0].V)
	r := pairs("a", 1)
	fmt.Println(plain(r[0]))
}
