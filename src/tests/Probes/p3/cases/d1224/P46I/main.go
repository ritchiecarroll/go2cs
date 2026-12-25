package main

import (
	"fmt"
	"strings"
)

// Func types whose names C# reserves or uses.
type Equals func(a, b int) bool
type ToString func() string
type GetHashCode func() int
type event func(int) int
type lock func() string
type Finalize[T any] func(T) T

func (e Equals) not(a, b int) bool { return !e(a, b) }
func run(l lock, e event) string    { return fmt.Sprint(l(), e(2)) }

func main() {
	var eq Equals = func(a, b int) bool { return a == b }
	var ts ToString = func() string { return "ts" }
	var gh GetHashCode = func() int { return 7 }
	var ev event = func(i int) int { return i + 1 }
	var lk lock = func() string { return "locked" }
	var fin Finalize[string] = strings.ToUpper
	type local func() string
	var lo local = func() string { return "local" }
	fmt.Println(1, eq(1, 1), eq.not(1, 1), ts(), gh(), ev(1), lk(), fin("f"), lo(), run(lk, ev), fmt.Sprintf("%T %T %T", eq, ev, fin))
	fs := []event{ev, func(i int) int { return i * 2 }}
	m := map[string]lock{"a": lk}
	var nilLock lock
	fmt.Println(2, fs[1](4), m["a"](), nilLock == nil, lk != nil, Equals(func(a, b int) bool { return a < b })(1, 2))
}
