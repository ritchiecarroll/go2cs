// KeyedSliceArrayGaps guards the zero elements a KEYED slice literal leaves between its keys when the element is an
// array, or a struct holding one. `[][2]int{2: {1, 2}}` has a `[2]int` of length 2 at 0 and at 1. golib's `array<T>`
// carries its length in the constructed instance, so a gap filled with C#'s `default` had length 0: it printed as `[]`,
// compared unequal to a zero `[2]int`, and the first write into it panicked. The array literal `[3][2]int{2: {1, 2}}`
// was always right, and is here beside the slice form.
package main

import "fmt"

type pair [2]int

type holder struct {
	name string
	at   [2]int
}

type grid [][2]int

type rows = [][2]int

type level int

const (
	low level = iota
	mid
	high
)

const (
	first = iota
	second
	third
	fourth
)

// A package-level table, the usual home of a keyed literal.
var limits = [][2]int{
	low:  {1, 2},
	high: {5, 6},
}

var words = [][2]string{1: {"a", "b"}}

func main() {
	a := [2]int{1, 2}

	// Literal keys.
	s := [][2]int{2: a}
	fmt.Println(s, len(s[0]), len(s[1]), s[0] == [2]int{})
	s[0][1] = 7
	s[1][0] = 8
	fmt.Println(s, a)

	// A positional element ahead of a keyed one, and one after it.
	m := [][2]int{a, 3: {3, 4}, {5, 6}}
	m[1][1]++
	m[2][0]--
	fmt.Println(m, len(m))

	// Keys that are constants, of int and of a defined type.
	c := [][2]int{second: a, fourth: a}
	c[first][0], c[third][1] = 1, 2
	fmt.Println(c)
	limits[mid][0] = 3
	limits[mid][1] = 4
	fmt.Println(limits)
	fmt.Printf("%q %d\n", words, len(words[0]))

	// The same through a defined slice type, an alias, and a pointer.
	g := grid{1: a}
	g[0][0] = 9
	r := rows{second: a}
	r[0][1] = 9
	p := &[][2]int{1: a}
	(*p)[0][1] = 9
	fmt.Println(g, r, *p)

	// Element types whose zero value holds an array further in.
	n := [][2][3]int{1: {1: {1, 2, 3}}}
	n[0][1][2] = 5
	n[1][0][0] = 6
	fmt.Println(n)
	h := []holder{1: {"x", a}, 3: {}}
	h[0].at[1] = 4
	h[2].name = "y"
	h[2].at[0] = 5
	fmt.Println(h)
	d := []pair{2: {1, 2}}
	d[0][1] = 3
	fmt.Println(d, d[1] == pair{})
	u := []struct{ at [2]int }{first: {a}, third: {a}}
	u[second].at[1] = 6
	fmt.Println(u)

	// Elided inner literals.
	e := [][][2]int{{1: {1, 2}}, {second: {3, 4}}}
	e[0][0][0] = 7
	e[1][0][1] = 8
	fmt.Println(e)
	k := map[string][][2]int{"k": {second: a}}
	k["k"][0][1] = 9
	fmt.Println(k)

	// Gaps reached by ranging, by reslicing and by copying.
	for i, v := range [][2]int{1: a} {
		v[1] += 10
		fmt.Println(i, v, len(v))
	}
	t := append([][2]int{2: a}[:2], a)
	copy(t[1][:], a[:])
	fmt.Println(t, cap(t))

	// No gap: every index is written, in and out of order.
	fmt.Println([][2]int{0: a, 1: {3, 4}}, [][2]int{second: a, first: {3, 4}})

	// The array form, and element types whose C# default is already Go's zero value.
	x := [3][2]int{2: a}
	x[0][0] = 1
	fmt.Println(x)
	fmt.Println([]int{2: 1}, [][]int{1: {1}}[0] == nil, []*[2]int{1: &a}[0] == nil, []map[string]int{1: {}}[0] == nil)

	definedArm()
}
