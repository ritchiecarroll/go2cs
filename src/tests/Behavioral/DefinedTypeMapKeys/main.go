package main

import (
	"fmt"
	"math"
	"os/user"
)

type Name string
type ID int
type Temp float64
type Cplx complex128
type Flag bool
type point struct{ x, y int }
type Ptr *point
type Ch chan int
type Pair struct {
	n Name
	i ID
}
type Copy Pair
type Quad [2]ID
type Names [2]Name
type Label Name

// The map answers as == does: a key is found by an equal one, a store under an equal one replaces, and a NaN is found by nothing.
func answers[K comparable](name string, a, same, other K) {
	m := map[K]string{a: "a"}
	_, self := m[a]
	_, eq := m[same]
	_, ne := m[other]
	m[same] = "s"
	m[other] = "o"
	n := len(m)
	delete(m, a)
	fmt.Println(name, a == same, a == other, self, eq, ne, n, len(m))
}

// Generic == over a defined type, and slices of them.
func index[K comparable](list []K, want K) int {
	for i, k := range list {
		if k == want {
			return i
		}
	}
	return -1
}

type mixed struct {
	names Names
	flag  Flag
	ch    Ch
	ptr   Ptr
	any   any
}

type withFloat struct {
	n Name
	t Temp
}

func semantics() {
	nan := math.NaN()
	neg := math.Copysign(0, -1)
	p, q := &point{1, 2}, &point{1, 2}
	c, d := make(chan int), make(chan int)
	answers("Name", Name("x"), Name([]byte{120}), Name("y"))
	answers("Name empty", Name(""), *new(Name), Name("y"))
	answers("Label", Label("x"), Label("x"), Label("X"))
	answers("ID", ID(1), ID(1), ID(-1))
	answers("Temp NaN", Temp(nan), Temp(nan), Temp(1))
	answers("Temp zero", Temp(0), Temp(neg), Temp(1))
	answers("Cplx NaN", Cplx(complex(nan, 0)), Cplx(complex(nan, 0)), Cplx(1))
	answers("Cplx zero", Cplx(0), Cplx(complex(neg, neg)), Cplx(1))
	answers("Flag", Flag(true), Flag(true), Flag(false))
	answers("Ptr", Ptr(p), Ptr(p), Ptr(q))
	answers("Ptr nil", Ptr(nil), *new(Ptr), Ptr(q))
	answers("Ch", Ch(c), Ch(c), Ch(d))
	answers("Ch nil", Ch(nil), *new(Ch), Ch(d))
	answers("Pair", Pair{"a", 1}, Pair{"a", 1}, Pair{"a", 2})
	answers("Copy", Copy{"a", 1}, Copy{"a", 1}, Copy{"b", 1})
	answers("Quad", Quad{1, 2}, Quad{1, 2}, Quad{2, 1})
	answers("Names", Names{"a", "b"}, Names{"a", "b"}, Names{"b", "a"})
	answers("[2]Temp NaN", [2]Temp{Temp(nan)}, [2]Temp{Temp(nan)}, [2]Temp{1})
	answers("[2]Temp zero", [2]Temp{0}, [2]Temp{Temp(neg)}, [2]Temp{1})
	answers("struct NaN", withFloat{"a", Temp(nan)}, withFloat{"a", Temp(nan)}, withFloat{"a", 1})
	answers("struct zero", withFloat{"a", 0}, withFloat{"a", Temp(neg)}, withFloat{"a", 1})
	answers("any Name", any(Name("x")), any(Name("x")), any("x"))
	answers("any Label", any(Label("x")), any(Label("x")), any(Name("x")))
	answers("any Temp", any(Temp(nan)), any(Temp(nan)), any(nan))
	z := map[Temp]int{0: 1}
	z[Temp(neg)] = 2
	for k, v := range z {
		fmt.Println("zero replaced", math.Signbit(float64(k)), v)
	}
	answers("mixed", mixed{Names{"a"}, true, c, p, Name("x")}, mixed{Names{"a"}, true, c, p, Name("x")}, mixed{Names{"a"}, true, c, p, Label("x")})
	answers("mixed channel", mixed{ch: c}, mixed{ch: c}, mixed{ch: d})
	answers("[2]Flag", [2]Flag{true}, [2]Flag{true, false}, [2]Flag{false, true})
	answers("[1]Ch", [1]Ch{c}, [1]Ch{c}, [1]Ch{d})
	answers("chan int", c, c, d)
	fmt.Println(index([]Name{"a", "b"}, "b"), index([]Flag{false, true}, true), index([]Ch{c, d}, d), index([]Temp{1, Temp(nan)}, Temp(nan)))
	// A key made of another string's bytes is the same key, and a defined type converts to its base and back.
	text := "namespace/name"
	m := map[Name]int{Name(text[:9]): 1, Name(text[10:]): 2}
	fmt.Println(m["namespace"], m["name"], m[Name([]byte("name"))], m["nam"], m[""])
}

type failing interface{ Error() string }

// One key, whichever interface its value came through, for a defined string of another package.
func throughInterfaces() {
	var narrow failing = user.UnknownUserError("x")
	var err error = user.UnknownUserError("x")
	m := map[any]int{user.UnknownUserError("x"): 1}
	m[narrow]++
	m[err]++
	n := map[failing]int{narrow: 1}
	n[err]++
	fmt.Println(len(m), m[any(narrow)], m[user.UnknownUserError("x")], m["x"], len(n), n[user.UnknownUserError("x")])
	type held struct{ v any }
	h := map[held]int{{narrow}: 1}
	fmt.Println(h[held{err}], h[held{user.UnknownUserError("x")}], h[held{user.UnknownUserError("y")}])
}

func main() {
	semantics()
	throughInterfaces()
}
