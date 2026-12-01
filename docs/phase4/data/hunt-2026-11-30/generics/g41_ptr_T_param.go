package main

import "fmt"

type P struct{ n int }

func Show[T any](v *T) any { return v }

func Same[T any](a, b *T) bool { return a == b }

func Store[T any](v *T) []any { return []any{v, any(v)} }

func Ctl(v *P) any { return any(v) }

func main() {
	p := &P{1}
	fmt.Println(Show(p) == any(p), Same(p, p), len(Store(p)), Ctl(p) == any(p))
	x := 5
	fmt.Println(*(Show(&x).(*int)))
}
