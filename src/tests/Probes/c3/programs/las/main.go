package main

import "fmt"

func f[K comparable, V any](k K, v V) any {
	type pair = struct {
		K K
		V V
	}
	p := pair{k, v}
	ps := []pair{p, {k, v}}
	return fmt.Sprint(p.K, p.V, len(ps), ps[1].V)
}

func main() { fmt.Println(f("a", 1), f(2, true)) }
