// Package lib declares aliases of map types whose keys and values name other aliases and foreign types.
package lib

import (
	"fmt"
	"io/fs"
	"net/http"
)

type PackageName = string
type Symbol = string

type Box[T any] struct{ V T }

type Header struct{ N int }

// The x/tools internal/imports shape: a map alias keyed and valued by other aliases.
type References = map[PackageName]map[Symbol]bool

type Hdrs = map[PackageName][]Header
type Ptrs = map[Symbol]*Header
type Pairs = map[PackageName][2]Symbol
type Chans = map[Symbol]chan PackageName
type Boxes = map[string]Box[PackageName]
type Stringers = map[string]fmt.Stringer
type Headers = map[string]http.Header
type Modes = map[string]fs.FileMode
type Tables = []map[PackageName]int

// A func type nested in a map or a slice: its parameter and result types name an alias too.
type Visitors = map[PackageName]func(PackageName) int
type Variadics = []func(string, ...Symbol) (n int, err error)

func Count(r References) int {
	n := 0
	for _, syms := range r {
		n += len(syms)
	}
	return n
}

type name string

func (n name) String() string { return "name:" + string(n) }

func Describe() string {
	h := Hdrs{"a": {{N: 1}, {N: 2}}}
	p := Ptrs{"b": &Header{N: 3}}
	q := Pairs{"c": {"x", "y"}}
	c := Chans{"d": make(chan PackageName, 1)}
	c["d"] <- "e"
	b := Boxes{"f": {V: "g"}}
	s := Stringers{"h": name("i")}
	w := Headers{"j": http.Header{"K": {"l"}}}
	m := Modes{"m": fs.ModeDir}
	t := Tables{{"n": 4}}
	return fmt.Sprint(len(h["a"]), p["b"].N, q["c"][1], <-c["d"], b["f"].V, s["h"], w["j"].Get("K"), m["m"].IsDir(), t[0]["n"])
}

func Visit() int {
	v := Visitors{"a": func(p PackageName) int { return len(p) }}
	w := Variadics{func(s string, syms ...Symbol) (int, error) { return len(s) + len(syms), nil }}
	n, _ := w[0]("ab", "c", "d")
	return v["a"]("abc") + n
}
