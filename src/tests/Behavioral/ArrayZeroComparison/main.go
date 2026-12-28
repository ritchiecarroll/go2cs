package main

import "fmt"

// Comparing with the zero value of an array of a type parameter, where the type argument is itself an array: a method and an
// exported function do not have its length, the value on the other side does.

type opt[T comparable] struct {
	V  T
	OK bool
}
type pair[T comparable] [2]T
type box[A ~[2]T, T comparable] struct {
	v A
	a [2]T
	o opt[T]
	p pair[T]
	q *[2]T
}

func (b box[A, T]) param() (bool, bool)  { return b.v == A{}, A{} != b.v }
func (b box[A, T]) array() (bool, bool)  { return b.a == [2]T{}, [2]T{} != b.a }
func (b box[A, T]) strukt() (bool, bool) { return b.o == opt[T]{}, b.o == opt[T]{OK: true} }
func (b box[A, T]) named() bool          { return b.p == pair[T]{} }
func (b box[A, T]) variable() bool       { var z [2]T; return b.a == z }
func (b box[A, T]) pointer() bool        { return *b.q == [2]T{} }
func (b box[A, T]) both() bool           { return A{} == A{} && [2]T{} == [2]T{} && opt[T]{} == opt[T]{} }
func (b box[A, T]) iface(x any) bool     { return x == any([2]T{}) }
func (b box[A, T]) call() bool           { return same(b.v, A{}) }
func (b box[A, T]) index(s []A) int      { return index(s, A{}) }
func (b box[A, T]) swtch() (s string) {
	switch b.v {
	case A{}:
		s = "zero"
	default:
		s = "other"
	}
	switch {
	case b.o == opt[T]{}:
		return s + " zero"
	}
	return s + " other"
}

func same[T comparable](x, y T) bool { return x == y }
func index[T comparable](s []T, x T) int {
	for i := range s {
		if s[i] == x {
			return i
		}
	}
	return -1
}

// Exported is called by a program that imports this package, with an array it alone knows.
func Exported[T comparable](a [2]T, o opt[T]) (bool, bool) { return a == [2]T{}, o == opt[T]{} }
func inner[T comparable](a [2]T, o opt[T]) (bool, bool)    { return a == [2]T{}, o == opt[T]{} }

func check[T comparable](name string, zero, one T) {
	z := box[[2]T, T]{[2]T{zero, zero}, [2]T{zero, zero}, opt[T]{zero, false}, pair[T]{zero, zero}, &[2]T{zero, zero}}
	n := box[[2]T, T]{[2]T{zero, one}, [2]T{zero, one}, opt[T]{one, false}, pair[T]{zero, one}, &[2]T{one, zero}}
	for _, b := range []box[[2]T, T]{z, n} {
		fmt.Print(name, ": ")
		fmt.Print(b.param())
		fmt.Print(" ")
		fmt.Print(b.array())
		fmt.Print(" ")
		fmt.Print(b.strukt())
		fmt.Print(" ", b.named(), b.variable(), b.pointer(), b.both(), " ", b.iface(any(b.a)), b.call(), b.index([][2]T{n.v, z.v}), " ", b.swtch(), " ")
		fmt.Print(Exported(b.a, b.o))
		fmt.Print(" ")
		fmt.Println(inner(b.a, b.o))
	}
}

type point struct{ X, Y int }
type cell [2]int

func main() {
	check("int", 0, 1)
	check("[2]int", [2]int{}, [2]int{0, 1})
	check("[2][3]string", [2][3]string{}, [2][3]string{1: {2: "x"}})
	check("[2]float64", [2]float64{}, [2]float64{0, 1})
	check("[1]any", [1]any{}, [1]any{0})
	check("[2]*int", [2]*int{}, [2]*int{1: new(int)})
	check("[2]point", [2]point{}, [2]point{1: {Y: 1}})
	check("cell", cell{}, cell{0, 1})

	// Types that differ in the length alone are not equal in an interface.
	fmt.Println(any([0]int{}) == any([2]int{}), any([2]int{}) == any([0]int{}), any([2]int{}) == any([2]int{}))
	m := map[any]int{[0]int{}: 1}
	fmt.Println(m[[2]int{}], m[[0]int{}])
}
