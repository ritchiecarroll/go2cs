package main

import "fmt"

var log []string

func i(n int) int { log = append(log, fmt.Sprint("i", n)); return n }

func s(n int) string { log = append(log, fmt.Sprint("s", n)); return fmt.Sprint(n) }

func pair(a int) (int, int) { log = append(log, fmt.Sprint("pair", a)); return a, a + 1 }

func vs(xs ...int) int { log = append(log, fmt.Sprint("vs", xs)); return len(xs) }

func show(name string) { fmt.Println(name, log); log = nil }

func main() {
	m := map[string]int{}
	a := make([]int, 9)
	x := 0

	m[s(1)], x = pair(vs(pair(i(2))))
	show("tuple, map first")
	x, m[s(1)] = pair(vs(pair(i(2))))
	show("tuple, map second")
	a[i(1)], a[i(2)] = pair(vs(pair(i(3))))
	show("tuple, two elements")
	m[s(1)] = vs(pair(i(2)))
	show("one, map")
	a[i(1)] = vs(pair(i(2)))
	show("one, element")
	a[i(1)] += vs(pair(i(2)))
	show("one, op")
	m[s(1)], x = vs(pair(i(2))), i(3)
	show("two values")
	x, a[i(1)] = i(2), vs(pair(i(3)))
	show("two values, second")
	*func() *int { i(1); return &x }(), a[i(4)] = pair(vs(pair(i(2))))
	show("tuple, deref")
	x, m[string(append([]byte("q"), s(1)[:0]...))] = pair(vs(pair(i(2))))
	show("tuple, append")
	x, m[s(1)] = pair(i(2) - vs(pair(i(3))))
	show("tuple, binary")
	fmt.Println(x, len(m), a)
}
