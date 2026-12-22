// TypeParamLocalElement guards a constraint whose slice or map holds a type this package declares: `[S ~[]Shape]`. The
// C# constraint names the element as the rest of the package does. A map's key may itself hold a bracket,
// `[M ~map[[2]int]string]`.
package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Shape interface{ Name() string }

type Dot struct{ id int }

func (d Dot) Name() string { return fmt.Sprint("dot", d.id) }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type Dots []Dot

type Index map[Key]Dot

type Key struct{ x, y int }

func names[S ~[]Shape](shapes S) []string {
	var out []string
	for _, s := range shapes {
		out = append(out, s.Name())
	}
	return out
}

func last[S ~[]Dot](dots S) S { return dots[len(dots)-1:] }

func boxes[S ~[]*Dot](dots S) int { dots[0].id++; return dots[0].id }

func rows[S ~[][]Dot](rows S) int { return len(rows[0]) }

func pairs[S ~[]Pair[string, int]](ps S) int { return ps[0].Val }

func open[S ~[]Pair[K, V], K comparable, V any](ps S) K { return ps[0].Key }

func at[M ~map[Key]Dot](m M, k Key) (Dot, bool) { d, ok := m[k]; return d, ok }

func grid[M ~map[[2]int]string](m M) string { return m[[2]int{1, 2}] }

func lists[M ~map[string][]Dot](m M) int { return len(m["a"]) }

func nested[M ~map[string]map[int]Dot](m M) Dot { return m["a"][1] }

func funcs[M ~map[string]func(Dot) []string](m M) []string { return m["f"](Dot{3}) }

func foreign[S ~[]time.Duration, M ~map[time.Month]*strings.Builder](s S, m M) (time.Duration, int) {
	return s[0], m[time.May].Len()
}

func feed[C ~chan Dot](c C) Dot { c <- Dot{8}; return <-c }

func keys[M ~map[K]V, K ~string, V any](m M) []string {
	var out []string
	for k := range m {
		out = append(out, string(k))
	}
	sort.Strings(out)
	return out
}

func main() {
	fmt.Println(names([]Shape{Dot{1}, Dot{2}}), last(Dots{{1}, {2}}), boxes([]*Dot{{4}}), rows([][]Dot{{{1}, {2}}}))
	fmt.Println(pairs([]Pair[string, int]{{"a", 5}}), open([]Pair[string, int]{{"k", 6}}))
	fmt.Println(at(Index{{1, 2}: {7}}, Key{1, 2}))
	fmt.Println(grid(map[[2]int]string{{1, 2}: "g"}), lists(map[string][]Dot{"a": {{1}}}), nested(map[string]map[int]Dot{"a": {1: {9}}}))
	fmt.Println(funcs(map[string]func(Dot) []string{"f": func(d Dot) []string { return []string{d.Name()} }}))
	b := &strings.Builder{}
	b.WriteString("abc")
	fmt.Println(foreign([]time.Duration{time.Second}, map[time.Month]*strings.Builder{time.May: b}))
	fmt.Println(feed(make(chan Dot, 1)), keys(map[string]int{"b": 1, "a": 2}))
}
