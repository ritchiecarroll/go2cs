// Which values meet another package's sealed interface.
package main

import (
	"fmt"

	"sg1/lib"
)

type G[E any] struct {
	lib.T
	V E
}

type GP[E any] struct {
	*lib.T
	V E
}

type G2[A, B any] struct {
	lib.T
	A A
	B B
}

type Deep[E any] struct{ G[E] }

type C[E any] struct {
	*lib.P
	V E
}

type CV[E any] struct {
	lib.P
	V E
}

type N[E any] struct {
	lib.T
	V E
}

func (N[E]) Name() string { return fmt.Sprint("n", 1) }

type NP[E any] struct {
	lib.T
	V E
}

func (*NP[E]) Name() string { return "np" }

type fake[E any] struct{ V E }

func (fake[E]) sealed() {}

type none[E any] struct{ V E }

type field[E any] struct {
	t lib.T
	V E
}

type plain struct{ lib.T }

func kind(v any) string {
	switch v.(type) {
	case lib.Named:
		return "named"
	case lib.SealedCount:
		return "count"
	case lib.Sealed:
		return "sealed"
	}
	return "no"
}

func all(v any) string {
	_, ok := v.(lib.Sealed)
	return fmt.Sprint(ok, lib.Is(v), lib.IsCount(v), lib.IsNamed(v), kind(v))
}

func must(v any) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	_ = v.(lib.Sealed)
	return "ok"
}

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string { return all(&G[int]{}) + " " + all(G[int]{}) + " " + must(&G[int]{}) }
func u0002() string { return all(&GP[string]{}) + " " + all(GP[string]{}) + " " + must(&GP[string]{}) }
func u0003() string { return all(&G2[int, string]{}) + " " + all(G2[int, []byte]{}) }
func u0004() string { return all(&Deep[int]{}) + " " + all(Deep[int]{}) }
func u0005() string { return all(&C[int]{P: &lib.P{N: 3}}) + " " + all(C[int]{P: &lib.P{N: 4}}) }
func u0006() string { return all(&CV[int]{}) + " " + all(CV[int]{}) }
func u0007() string { return all(&N[int]{}) + " " + all(N[int]{}) }
func u0008() string { return all(&NP[int]{}) + " " + all(NP[int]{}) }
func u0009() string { return all(&fake[int]{}) + " " + all(fake[int]{}) + " " + must(&fake[int]{}) }
func u0010() string { return all(&none[int]{}) + " " + all(&field[int]{}) + " " + must(&none[int]{}) }
func u0011() string {
	return all(&plain{}) + " " + all(plain{}) + " " + all(&lib.T{}) + " " + all(&lib.P{}) + " " + all(lib.P{})
}
func u0012() string {
	return all(&lib.Own[int]{}) + " " + all(lib.Own[int]{}) + " " + all(&lib.OwnP[int]{}) + " " + all(lib.OwnP[int]{})
}

func u0013() string {
	p := &G[int]{V: 1}
	var a, b lib.Sealed = p, p
	var c lib.Sealed = &G[int]{V: 1}
	var d lib.Sealed = G[int]{V: 1}
	var e lib.Sealed = G[int]{V: 1}
	m := map[lib.Sealed]int{a: 1, d: 2}
	m[b]++
	m[e]++
	return fmt.Sprint(a == b, a == c, d == e, a == d, len(m), m[p], a.(*G[int]).V, fmt.Sprintf("%T %T", a, d))
}

func u0014() string {
	vs := []any{&G[int]{}, &G[string]{}, &GP[int]{}, &fake[int]{}, &C[int]{P: &lib.P{N: 7}}, 3, nil}
	s := ""
	for _, v := range vs {
		if x, ok := v.(lib.SealedCount); ok {
			s += fmt.Sprint("c", x.Count())
		} else if _, ok := v.(lib.Sealed); ok {
			s += "s"
		} else {
			s += "-"
		}
	}
	return s
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
}
