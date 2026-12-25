// Review probe: ordinary type arguments through functions that carry the companion for elements.
package main

import "fmt"

type row [4]byte
type grid [2]row
type rec struct {
	id   [3]int
	name string
	next *rec
}
type box[V any] struct {
	v V
	n int
}
type shape interface{ area() int }

func made[V any](n int) []V      { return make([]V, n) }
func arr[V any]() [2]V           { var a [2]V; return a }
func lit[V any](one V) [3]V      { return [3]V{one} }
func ptr[V any]() *[2]V          { return new([2]V) }
func grow[V any](n int) []V      { s := make([]V, 1, n); return s[:n] }
func nested[V any]() [2][2]V     { var a [2][2]V; return a }
func keyed[V any](one V) []V     { return []V{3: one} }

func use[V any](name string, one V) {
	s := made[V](2)
	a := arr[V]()
	fmt.Println(name, s, a, lit(one), *ptr[V](), grow[V](3), nested[V](), keyed(one))
}

func main() {
	fmt.Println(len(made[[2]int](1)[0]), len(arr[[2]int]()[0]), len(lit([2]int{})[1]), len(ptr[[2]int]()[0]), len(grow[[2]int](2)[1]), len(nested[[2]int]()[0][0]), len(keyed([2]int{})[0]))
	use("row", row{1})
	use("grid", grid{{1}})
	use("rec", rec{name: "x"})
	use("box[int]", box[int]{1, 2})
	use("box[row]", box[row]{row{1}, 2})
	use("*rec", &rec{})
	use("shape", shape(nil))
	use("map", map[string]int{"a": 1})
	use("func", func() {})
	use("complex", 1+2i)
	use("error", error(nil))
	use("[]row", []row{{1}})
	use("bool", true)

	// Elements are separate values.
	s := made[row](2)
	s[0][1] = 7
	g := made[grid](2)
	g[1][0][2] = 9
	r := made[rec](2)
	r[0].id[1] = 5
	a := arr[rec]()
	a[1].id[2] = 6
	fmt.Println(s, g, r[0].id, r[1].id, a[0].id, a[1].id)
}
