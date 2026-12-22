// Regression test: a defined type over an INSTANTIATED generic slice, map or array.
//
// `type names lib.List[string]` is a slice in Go: made, indexed, assigned, appended to, sliced,
// ranged and len()'d like its base, whose element type is the generic declaration's at the
// instantiation's types. The type generator wrote the declaration's own type parameter into the
// wrapper of a base in the same package (`type ints list[int]`: CS0246 on T), and declined a
// generic base in another package, whose wrapper then had no slice or map surface (CS0021 at an
// index, CS0315 at len).
//
// Also covered: a generic wrapper whose parameter has another name than its base's, a wrapper that
// passes its parameters in the other order, chains, an element written in terms of T, a struct
// element of the other package, and the conversions both ways.
package main

import (
	"fmt"

	"DefinedOverGenericContainer/lib"
)

type list[T any] []T

type grid[T any] [][]T

type dict[K comparable, V any] map[K]V

type arr[T any] [3]T

// Over a declaration of the same package.
type ints list[int]

type board grid[int]

type wrap[U any] list[U]

type words wrap[string]

type ages dict[string, int]

type swap[V any, K comparable] dict[K, V]

type flags swap[bool, string]

type triple arr[int]

// Over another package's declaration.
type names lib.List[string]

type entries lib.List[lib.Entry]

type outer[U any] lib.List[U]

type hop outer[int]

type scores lib.Dict[string, int]

type window lib.Arr[int]

func (n names) join() string {
	s := ""
	for i, v := range n {
		s += fmt.Sprint(i, v, ";")
	}
	return s
}

func total(o hop) (sum int) {
	for _, v := range o {
		sum += v
	}
	return
}

func main() {
	is := ints{1, 2, 3}
	is[1] = 5
	is = append(is, 4)
	fmt.Println(is, len(is), is[1:3], list[int](is)[0])

	b := make(board, 2)
	b[1] = []int{7, 8}
	fmt.Println(len(b), b[0] == nil, b[1][1])

	w := wrap[int]{9}
	ws := words{"x", "y"}
	ws[0] += "z"
	fmt.Println(w[0], ws[0], len(ws))

	a := ages{"k": 1}
	a["k"]++
	a["z"] = 2
	v, ok := a["none"]
	fmt.Println(len(a), a["k"], v, ok)
	delete(a, "z")
	fmt.Println(len(dict[string, int](a)))

	f := flags{"on": true}
	f["off"] = false
	fmt.Println(len(f), f["on"], f["off"])

	t := triple{1, 2, 3}
	u := t
	u[2] = 30
	fmt.Println(t[2], u[2], len(t))

	base := lib.List[string]{"a", "b"}
	n := names(base)
	n[1] = "c"
	fmt.Println(base[1], n.join(), len(n), lib.List[string](n).First())
	n = append(n, "d")
	fmt.Println(n, cap(n) >= 3, len(base))

	es := entries{{N: 1}, {N: 2}}
	es[0].N = 10
	fmt.Println(es[0].N+es[1].N, len(es))

	fmt.Println(outer[bool]{true}[0], total(hop{4, 5, 6}))

	sc := make(scores)
	sc["p"] = 3
	for k, v := range sc {
		fmt.Println(k, v)
	}
	var none scores
	fmt.Println(none == nil, len(none), none["q"], lib.Dict[string, int](sc)["p"])

	win := window{1, 2, 3}
	win[0] = 11
	fmt.Println(win[0], len(win), lib.Arr[int](win)[0])

	il := lib.IList{1, 2}
	il[1] = 6
	fmt.Println(il[1], len(il), lib.List[int](il).First(), lib.IDict{"q": 3}["q"])
}
