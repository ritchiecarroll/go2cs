// A map element keyed by a string made of bytes, updated by `op=`, `++` or an assignment, with calls on the right that
// change the bytes, the map or the element.
package main

import "fmt"

type K string

type cell struct{ n int }

type holder struct{ m map[string]int }

var (
	key = []byte("k")
	m   = map[string]int{}
	arr [1]byte
)

func two() (int, int)            { return 1, 2 }
func add(a, b int) int           { return a + b }
func write(c byte) int           { key[0] = c; return 8 }
func writeTwo(c byte) (int, int) { key[0] = c; return 8, 1 }
func drop(k string) int          { delete(m, k); return 3 }
func set(k string, n int) int    { m[k] = n; return 2 }
func get() map[string]int        { return m }

func reset() {
	key = []byte("k")
	arr[0] = 'k'
	m = map[string]int{"k": 100, "z": 200}
}

func show(label string) string { return fmt.Sprint(label, m, string(key)) }

func bump[S ~string, V ~int](mm map[S]V, b []byte) {
	mm[S(b)] += V(add(two()))
	mm[S(b)] -= V(add(writeTwo('z')))
	mm[S(b)]++
}

func main() {
	// 1: the plain forms, no call on the right, one call, a spread call
	reset()
	m[string(key)] += 1
	m[string(key)] += add(1, 1)
	m[string(key)] += add(two())
	m[string(key)]++
	m[string(key)]--
	fmt.Println(1, show("a"))

	// 2: a call on the right changes the bytes of the key
	reset()
	m[string(key)] += write('z')
	a := show("a")
	reset()
	m[string(key)] -= add(writeTwo('z'))
	b := show("b")
	reset()
	m[string(key[:1])] += add(writeTwo('z')) + write('k')
	c := show("c")
	reset()
	m[string(arr[:])] += add(two())
	m[string(arr[:])] *= 2
	fmt.Println(2, a, b, c, show("d"))

	// 3: a call on the right deletes or stores the element, or makes a new one
	reset()
	m[string(key)] += drop("k")
	a = show("a")
	reset()
	m[string(key)] += set("k", 5) + add(two())
	b = show("b")
	reset()
	m[string(key)] += set("q", 1) + add(two())
	fmt.Println(3, a, b, show("c"))

	// 4: the map is a call's result, a field, behind a pointer, an element of a map
	reset()
	h := holder{m}
	p := &m
	mm := map[string]map[string]int{"o": m}
	get()[string(key)] += add(two())
	h.m[string(key)] += add(two())
	(*p)[string(key)] += add(two())
	mm[string([]byte("o"))][string(key)] += add(two())
	mm[string([]byte("o"))][string(key)] += add(writeTwo('z'))
	fmt.Println(4, show("a"), len(mm))

	// 5: key types: a defined string, a concatenation, a struct, a type parameter
	reset()
	ks := map[K]int{"k": 1, "z": 2}
	cat := map[string]int{"kx": 1, "zx": 2}
	type sk struct{ a, b string }
	sm := map[sk]int{}
	ks[K(key)] += add(two())
	ks[K(key)] += add(writeTwo('z'))
	reset()
	cat[string(key)+"x"] += add(two())
	cat[string(key)+"x"] += add(writeTwo('z'))
	reset()
	sm[sk{string(key), "s"}] += add(writeTwo('z'))
	sm[sk{b: string(key), a: "t"}] += add(two())
	gm := map[K]int{"k": 10, "z": 20}
	reset()
	bump(gm, key)
	fmt.Println(5, ks, cat, sm, gm, string(key))

	// 6: element types: a string, a float, a pointer's field, a slice's element
	reset()
	words := map[string]string{"k": "w", "z": "y"}
	fl := map[string]float64{"k": 1.5}
	cells := map[string]*cell{"k": {1}, "z": {2}}
	lists := map[string][]int{"k": {1, 2}, "z": {3, 4}}
	words[string(key)] += fmt.Sprint(add(two()))
	fl[string(key)] /= float64(add(two()))
	cells[string(key)].n += add(writeTwo('z'))
	reset()
	lists[string(key)][add(two())-2] += add(writeTwo('z'))
	cells[string(key)].n++
	fmt.Println(6, words, fl, cells["k"].n, cells["z"].n, lists, string(key))

	// 7: assignments that are not updates, and reads: these keep their order
	reset()
	m[string(key)] = write('z')
	a = show("a")
	reset()
	m[string(key)] = m[string(key)] + add(writeTwo('z'))
	b = show("b")
	reset()
	x := m[string(key)] + write('z')
	y, ok := m[string(key)]
	m[string(key)], x = m[string(key)]+add(two()), x+1
	fmt.Println(7, a, b, show("c"), x, y, ok)

	// 8: other targets with a spread call on the right
	reset()
	sl := []int{1, 2, 3}
	sl[len(string(key))] += add(two())
	sl[add(two())-3] <<= add(two())
	var arr2 [2]int
	arr2[len(m)-1] += add(writeTwo('z'))
	n := 1
	n += add(two())
	pn := &n
	*pn *= add(two())
	fmt.Println(8, sl, arr2, n, string(key))
}
