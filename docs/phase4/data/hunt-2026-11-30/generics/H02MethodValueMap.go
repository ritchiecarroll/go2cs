package main

import (
	"fmt"
	"sort"
)

type Acc[T int | float64] struct{ total T }

func (a *Acc[T]) Add(v T) T { a.total += v; return a.total }
func (a Acc[T]) String() string { return fmt.Sprintf("<%v>", a.total) }

func main() {
	var ai Acc[int]
	var af Acc[float64]
	ops := map[string]func(int) int{"add": ai.Add}
	ops["add"](3)
	ops["add"](4)
	fmt.Println(ai.total, ai)
	fs := []func(float64) float64{af.Add, af.Add}
	fs[0](1.5)
	fs[1](1)
	fmt.Println(af.total, af, []Acc[float64]{af, {total: 2}})
	keys := []string{}
	for k := range ops {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(keys)
	var st fmt.Stringer = ai
	fmt.Println(st)
}
