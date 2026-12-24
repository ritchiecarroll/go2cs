package main

import "fmt"

// A map element keyed by string(b) that `op=` or `++` updates, with calls on the right that a spread or a read moves
// ahead of the statement. The element stays the target: it was read into a temp, and the sum was stored there.
type tag struct {
	name string
	n    int
}

var (
	key    = []byte("k")
	counts = map[string]int{}
)

func two() (int, int)            { return 1, 2 }
func add(a, b int) int           { return a + b }
func write(c byte) int           { key[0] = c; return 8 }
func writeTwo(c byte) (int, int) { key[0] = c; return 8, 1 }
func replace(s string) int       { key = []byte(s); return 8 }
func store(k string, n int) int  { counts[k] = n; return 2 }

func renew() int {
	counts = map[string]int{"new": 1}
	return 4
}

func updated(label string, update func()) {
	key = []byte("k")
	counts = map[string]int{"k": 100, "z": 200}
	update()
	fmt.Println(label, counts, string(key))
}

func updatesByBytes() {
	updated("spread", func() { counts[string(key)] += add(two()) })
	updated("write", func() { counts[string(key)] += write('z') })
	updated("write, spread", func() { counts[string(key)] += add(writeTwo('z')) })
	updated("divide", func() { counts[string(key)] /= write('z') })
	updated("remainder", func() { counts[string(key)] %= add(writeTwo('z')) })
	updated("replaced key", func() { counts[string(key)] -= replace("z") })
	updated("stored element", func() { counts[string(key)] += store("k", 5) + add(two()) })
	updated("new map", func() { counts[string(key)] += add(renew(), store("k", 7)) })
	updated("part", func() { counts[string(key[:1])] *= add(writeTwo('z')) })
	updated("parentheses", func() { (counts[(string(key))]) |= add(writeTwo('z')) + write('q') })
	updated("shift", func() { counts[string(key)] <<= add(two()) })
	updated("both sides", func() { counts[string(key)] += counts[string(key)] + add(writeTwo('z')) })
	updated("increment", func() { counts[string(key)]++ })

	b := []byte("k")
	tags, pairs := map[tag]int{}, map[[2]string]int{}
	words, scales := map[string]string{"k": "s"}, map[string]float64{"k": 1.5}
	lists := map[string][]int{"k": {1, 2}}
	letters := func(c byte) (string, string) { b[0] = c; return "p", "q" }
	join := func(a, b string) string { return a + b }

	tags[tag{string(b), 1}] += add(two())
	tags[tag{n: 2, name: string(b)}] += add(two())
	pairs[[2]string{string(b), "c"}] += add(two())
	scales[string(b)] *= float64(add(two()))
	lists[string(b)][add(two())-2] += add(two())
	words[string(b)] += join(letters('z'))
	fmt.Println(tags, pairs, scales, lists, words, string(b))
}
