// Guards the lowered form of a range-over-func loop: `for v := range seq { body }` converts to a call of seq with
// the body as its yield function, which is how Go's compiler lowers the statement. RangeFuncOracle checks the lowered
// form against Go's own tests of the statement; this row holds the ordinary shapes of the body, each of which the
// converter rewrites: continue and break, a return of named and of unnamed results, a method that writes through its
// receiver, a loop inside a loop with breaks, continues and a switch between them, the assignment form
// (`for i, s = range seq`), every choice of loop variables, a range expression that is a variable, closures that
// capture the loop variable, one that shadows a local, one the body declares again, and a standard-library iterator.
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

type box struct {
	n    int
	seen []int
}

func count(n int) iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
	return walk
}

func pairs(n int) func(yield func(int, string) bool) {
	return func(yield func(int, string) bool) {
		for i := 0; i < n; i++ {
			if !yield(i, fmt.Sprint(i)) {
				return
			}
		}
	}
}

func sum(n int) int {
	total := 0
	for v := range count(n) {
		if v == 3 {
			continue
		}
		if v == 7 {
			break
		}
		total += v
	}
	return total
}

func find(n int, want int) (idx int, name string, ok bool) {
	for i, s := range pairs(n) {
		if i == want {
			return i, s, true
		}
	}
	return -1, "", false
}

func find2(n int, want int) (int, string) {
	for i, s := range pairs(n) {
		if i == want {
			return i, s
		}
	}
	return -1, ""
}

func (b *box) fill(n int) {
	for v := range count(n) {
		b.n++
		b.seen = append(b.seen, v)
	}
}

func nested(n int) (int, bool) {
	total := 0
	for i := range count(n) {
		for j := range count(n) {
			if j > i {
				break
			}
			if i+j == 5 {
				return total, true
			}
			total += j
		}
		for k := 0; k < 3; k++ {
			if k == 1 {
				continue
			}
			if k == 2 {
				break
			}
			total++
		}
		switch i {
		case 1:
			continue
		case 2:
			break
		}
	}
	return total, false
}

func assignForm(n int) (int, string) {
	var i int
	var s string
	for i, s = range pairs(n) {
	}
	return i, s
}

func keyOnly(n int) int {
	c := 0
	for range pairs(n) {
		c++
	}
	for i := range pairs(n) {
		c += i
	}
	for _, s := range pairs(n) {
		c += len(s)
	}
	return c
}

func byName(n int) int {
	seq := count(n)
	c := 0
	for v := range seq {
		c += v
	}
	return c
}

func closures(n int) []func() int {
	var fs []func() int
	for v := range count(n) {
		fs = append(fs, func() int { return v * v })
	}
	return fs
}

func shadow(n int) int {
	v := 100
	for v := range count(n) {
		_ = v
	}
	for v := range count(n) {
		_ = v
	}
	return v
}

func withMaps() []string {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := slices.Sorted(maps.Keys(m))
	var out []string
	// Named, so the loop stays a lowered loop, which this program tests.
	pairsOf := slices.All(keys)
	for i, k := range pairsOf {
		out = append(out, fmt.Sprint(i, k, m[k]))
	}
	return out
}

// A `:=` in the body that names the loop variable declares a new variable, as in any loop body: the loop variable
// belongs to the loop statement, one scope out. Here the new one has another type, and a closure made before the
// declaration still reads the loop variable.
func redeclare(n int) []string {
	var out []string
	for v := range count(n) {
		get := func() int { return v }
		v, odd := fmt.Sprint("#", v), v%2 == 1
		out = append(out, fmt.Sprint(get(), v, odd))
	}
	return out
}

// The same with a `var` declaration.
func redeclareVar(n int) int {
	total := 0
	for v := range count(n) {
		total += v
		var v float64 = 0.5
		total += int(v * 4)
	}
	return total
}

// A blank line after a loop stays a blank line after the statements the loop converts to.
func spaced(n int) int {
	total := 0
	for v := range count(n) {
		total += v
	}

	total *= 2
	for v := range count(n) {
		if v == 2 {
			return total
		}
	}

	return -total
}

type flag struct{ name string }

func (f flag) show(on bool) string { return fmt.Sprint(f.name, "=", on) }

func flagName(fs []flag, i int) string { return fs[i].name }

// A method value stored under a key that a call computes, in a function with a converted loop. The loop's body
// captures names, so the call moves ahead of the statement; the copy of the receiver follows it with no blank line.
func table(fs []flag) []string {
	names := map[string]func(bool) string{}
	for i := 0; i < len(fs); i++ {
		field := fs[i]
		names[flagName(fs, i)] = field.show
	}
	var out []string
	for i := range count(len(fs)) {
		show := names[fs[i].name]
		out = append(out, show(i%2 == 0))
	}
	return out
}

func main() {
	fmt.Println(sum(10))
	fmt.Println(find(5, 3))
	fmt.Println(find(5, 9))
	fmt.Println(find2(5, 4))
	b := &box{}
	b.fill(3)
	b.fill(3)
	fmt.Println(b.n, b.seen)
	fmt.Println(nested(4))
	fmt.Println(nested(9))
	fmt.Println(assignForm(4))
	fmt.Println(keyOnly(4))
	fmt.Println(byName(5))
	for _, f := range closures(4) {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	fmt.Println(shadow(3))
	fmt.Println(withMaps())
	fmt.Println(redeclare(3))
	fmt.Println(redeclareVar(4))
	fmt.Println(spaced(4))
	fmt.Println(table([]flag{{"a"}, {"b"}, {"c"}}))
}
