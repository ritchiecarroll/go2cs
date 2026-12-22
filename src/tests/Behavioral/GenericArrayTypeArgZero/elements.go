package main

import "fmt"

// The ELEMENTS an unexported generic function builds at their zero: of make([]V, n) and its spare capacity, of an array
// of V, and of a literal that leaves some out. When V is an unnamed array its length reaches them as it reaches `var v V`,
// through the array-dims companion.

type held struct {
	id [3]int
	n  int
}

func made[V any]() []V             { return make([]V, 2) }
func madeCap[V any]() []V          { s := make([]V, 1, 3); return s[:3] }
func madeOfArrays[V any]() [][2]V  { return make([][2]V, 1) }
func madeNested[V any]() [][]V     { s := make([][]V, 1); s[0] = make([]V, 1); return s }
func varArray[V any]() [2]V        { var a [2]V; return a }
func varNested[V any]() [1][2]V    { var a [1][2]V; return a }
func emptyLit[V any]() [2]V        { return [2]V{} }
func newArray[V any]() *[2]V       { return new([2]V) }
func resultArray[V any]() (a [2]V) { return }
func shortLit[V any](one V) [3]V   { return [3]V{one} }
func keyedLit[V any](one V) [3]V   { return [...]V{2: one} }
func keyedSlice[V any](one V) []V  { return []V{2: one} }
func fullLit[V any](one V) [2]V    { return [2]V{one, one} }

func missed[V any]() [2]V { m := map[string][2]V{}; return m["x"] }

func missedVia[M ~map[string][2]V, V any](m M) [2]V { return m["x"] }

// A struct declared in the function is a C# type outside it, so its own array of V takes no length (Known issues); the
// function still builds, and its other zeros are right.
func localStruct[V any]() (V, int) {
	var z V
	var s struct {
		a [2]V
		n int
	}
	made := make([]struct{ a [2]V }, 1)
	return z, len(s.a) + len(made[0].a)
}

func address[V any]() *V {
	xs := make([]V, 2)
	return &xs[1]
}

func ranged[V any]() (n int, last V) {
	for _, v := range make([]V, 3) {
		n++
		last = v
	}
	return
}

func appended[V any](one V) []V {
	return append([]V{one}, make([]V, 2)...)
}

func inLiteral[V any]() V {
	f := func() []V { return make([]V, 1) }
	return f()[0]
}

// A generic that only passes its type parameter on carries the length too.
func forwarded[V any]() []V { return made[V]() }

func rows[V any](name string, one V) {
	fmt.Println(name, made[V](), madeCap[V](), madeOfArrays[V](), madeNested[V]())
	fmt.Println(name, varArray[V](), varNested[V](), emptyLit[V](), *newArray[V](), resultArray[V]())
	fmt.Println(name, shortLit(one), keyedLit(one), keyedSlice(one), fullLit(one))
	n, last := ranged[V]()
	fmt.Println(name, *address[V](), n, last, appended(one), inLiteral[V](), forwarded[V]())
	z, count := localStruct[V]()
	fmt.Println(name, missed[V](), missedVia(map[string][2]V{}), z, count)
}

func elements() {
	rows("[3]int", [3]int{1, 2, 3})
	rows("[2][2]int", [2][2]int{{1}, {2}})
	rows("[2]held", [2]held{{n: 1}})
	rows("held", held{n: 1})
	rows("int", 1)
	rows("[]int", []int{1})
	rows("string", "s")

	// Each element is an array of its own, and one call's length is not another's.
	s := made[[3]int]()
	s[0][1] = 7
	*address[[3]int]() = [3]int{9}
	a := varArray[[4]int]()
	a[1][3] = 8
	fmt.Println(s, a, len(made[[1]int]()[1]), len(made[[5]int]()[1]))
}
