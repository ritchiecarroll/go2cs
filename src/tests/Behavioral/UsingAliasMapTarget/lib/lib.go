// Package lib declares aliases of map types whose keys and values name other aliases and foreign types.
package lib

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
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

// Value and Source are defined over interfaces, which C# writes as aliases too: where another alias names one, at any depth,
// it names the interface. Open policy agent's `type HashMap = TypedHashMap[T, T]` over `type T any` is such a type.
type Value any
type Source io.Reader

type Pair[K, V any] struct {
	Key K
	Val V
}

type Values = []Value
type ByName = map[Symbol]Value
type Same = Pair[Value, Value]
type Mixed = Pair[[]Value, map[int]Source]
type Reads = func(Value) Source
type Queue = chan Value
type Held = *Pair[Value, Source]

func (p Pair[K, V]) Swapped() Pair[V, K] { return Pair[V, K]{p.Val, p.Key} }

func Nested() string {
	var read Reads = func(v Value) Source { return strings.NewReader(fmt.Sprint(v)) }
	text, _ := io.ReadAll(read(42))
	queue := make(Queue, 1)
	queue <- "sent"
	mixed := Mixed{[]Value{1, nil}, map[int]Source{2: read("q")}}
	held := Held(&Pair[Value, Source]{"h", read("held")})
	more, _ := io.ReadAll(held.Val)
	return fmt.Sprint(Values{1, "two"}, ByName{"a": 1.5}, Same{1, "x"}.Swapped(), string(text), <-queue, len(mixed.Key), len(mixed.Val), held.Key, string(more))
}
