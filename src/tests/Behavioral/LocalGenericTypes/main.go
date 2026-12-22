// Regression test: a GENERIC type declared in a function.
//
// `type LS[T any] []T` inside main is lifted to member level, `main_LS<T>`, because C# declares no
// type in a method body. An instantiation is another type to go/types, which the converter's table
// of lifts does not hold, so every use kept the Go name, `LS<nint>`, and nothing declared it
// (CS0246). A local generic interface lost its type parameters as well.
//
// Covered: every kind of local type, a self-reference, a local type over another local one, the
// positions a type can be written in, a type switch over two instantiations, and two functions
// that declare the same names with different parameters.
package main

import "fmt"

type id[T any] int

type named string

func (n named) Get() string { return string(n) }

func kinds() {
	type LN[T any] id[T]
	type LS[T any] []T
	type LA[T any] [2]T
	type LC[T any] chan T
	type LM[K comparable, V any] map[K]V
	type LF[T any] func(T) T

	n := LN[string](3)
	s := LS[int]{1, 2}
	s = append(s, 3)
	a := LA[string]{"p", "q"}
	b := a
	b[0] = "r"
	c := make(LC[int], 1)
	c <- 4
	m := LM[string, int]{"k": 1}
	m["j"] = 2
	f := LF[int](func(i int) int { return i * 2 })

	fmt.Println(int(n)+1, s, len(s), a[0], b[0], <-c, m["k"]+m["j"], len(m), f(21))
}

func structs() {
	type LP[T any] struct {
		X    T
		next *LP[T]
	}
	type LW[T any] LP[T]
	type LI[T any] interface{ Get() T }

	p := &LP[string]{X: "a"}
	p.next = &LP[string]{X: "b"}
	w := LW[int]{X: 6}
	ps := []LP[int]{{X: 1}, {X: 2}}
	mp := map[string]*LP[int]{"z": {X: 3}}
	mp["z"].X++
	var z LP[bool]
	var i LI[string] = named("n")

	sum := func(all []LP[int]) (r int) {
		for _, v := range all {
			r += v.X
		}
		return
	}

	fmt.Println(p.next.X, w.X, ps[1].X, mp["z"].X, z.X, z.next == nil, sum(ps), i.Get(), LP[int](w).X)

	for _, e := range []any{LP[int]{X: 7}, LP[string]{X: "s"}, w} {
		switch v := e.(type) {
		case LP[int]:
			fmt.Println("int", v.X)
		case LP[string]:
			fmt.Println("string", v.X)
		default:
			_, ok := e.(LW[int])
			fmt.Println("other", ok)
		}
	}
}

// again declares names kinds and structs declare, with other parameters.
func again() {
	type LS[A, B any] struct {
		First  A
		Second []B
	}
	type LI[K, V any] interface{ Get() V }

	s := LS[string, int]{"x", []int{5}}
	var i LI[int, string] = named("o")
	fmt.Println(s.First, s.Second[0], i.Get())
}

// within is generic itself; its local type names only its own parameter.
func within[T any](v T) {
	type L[K any] struct{ K K }
	l := L[T]{v}
	n := &L[int]{K: 4}
	n.K++
	fmt.Println(l.K, n.K)
}

func main() {
	kinds()
	structs()
	again()
	within("w")
}
