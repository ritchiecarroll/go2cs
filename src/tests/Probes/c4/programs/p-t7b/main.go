package main

import "fmt"

func f[K comparable, V any](k K, v V) {
	type pair = struct{ K K; V V }
	p := pair{k, v}
	fmt.Println(p.K, p.V)
}

func main() { f("a", 1) }
