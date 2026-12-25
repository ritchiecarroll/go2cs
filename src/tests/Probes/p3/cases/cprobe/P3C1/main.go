// Review probe: types that meet another package's sealed interfaces through an embed and are never converted to one.
package main

import (
	"fmt"
	"reflect"

	"go2cs/P3C1/lib"
	"go2cs/P3C1/mid"
)

type A struct{ lib.V }
type B struct {
	*lib.V
	n int
}
type C struct{ lib.P }
type CP struct{ *lib.P }
type D struct{ A }
type E struct{ mid.M }
type F[T any] struct {
	lib.V
	x T
}
type G struct {
	lib.V
	lib.P
}
type H A
type I struct{ lib.V }

func (I) String() string    { return "own I" }
func (i *I) Name() string   { return "own name " + i.N }
func (i I) size() lib.Level { return 99 }

type J struct {
	lib.V
	fmt.Stringer
}
type K struct{ v lib.V }
type L struct {
	lib.V `json:"v"`
	Tag   string
}
type N struct{ mid.N }
type O struct {
	E
	n int
}
type mine interface {
	lib.Sized
	Extra() int
}
type Q struct{ lib.V }

func (Q) Extra() int { return 5 }

type R struct{ *A }

func local[T any](v lib.V, x T) any {
	type inner struct {
		lib.V
		x T
	}
	return inner{v, x}
}

func show(name string, value any) {
	_, isMine := value.(mine)
	fmt.Printf("%-4s%s | %t %t\n", name, lib.Ask(value), mid.IsNode(value), isMine)
}

func main() {
	v := lib.V{N: "vv"}
	show("A", A{v})
	show("*A", &A{v})
	show("B", B{&v, 1})
	show("*B", &B{&v, 1})
	c := C{}
	show("C", c)
	show("*C", &c)
	fmt.Println(c.Count)
	p := &lib.P{}
	show("CP", CP{p})
	show("*CP", &CP{p})
	fmt.Println(p.Count)
	show("D", D{A{v}})
	show("*D", &D{A{v}})
	show("E", E{mid.M{V: v}})
	show("*E", &E{mid.M{V: v}})
	show("F", F[int]{v, 1})
	show("*F", &F[string]{v, "s"})
	show("G", G{V: v})
	show("*G", &G{V: v})
	show("H", H{v})
	show("*H", &H{v})
	show("I", I{v})
	show("*I", &I{v})
	show("J", J{V: v})
	show("K", K{v})
	show("L", L{V: v})
	show("N", N{mid.N{V: v}})
	show("O", O{E: E{mid.M{V: v}}})
	show("Q", Q{v})
	show("*Q", &Q{v})
	show("R", R{&A{v}})
	show("mM", mid.M{V: v})
	show("mMP", mid.MP{P: &lib.P{}})
	show("loc", local(v, 3))
	type here struct{ lib.V }
	show("here", here{v})
	show("anon", struct{ lib.V }{v})
	show("int", 3)

	// The interface value an assertion gives: equal to itself, back to the concrete type, a map key.
	a := A{v}
	s1, s2 := lib.AsSized(a), lib.AsSized(a)
	back, isA := s1.(A)
	fmt.Println(s1 == s2, isA, back == a, lib.SizeOf(s1), lib.AsSized(K{v}) == nil)
	seen := map[lib.Sized]int{s1: 1}
	seen[lib.AsSized(A{v})]++
	seen[lib.AsSized(Q{v})]++
	fmt.Println(len(seen), seen[s2])
	fmt.Printf("%v %+v %T %v\n", a, a, s1, s1)
	sized := reflect.TypeFor[lib.Sized]()
	fmt.Println(reflect.TypeOf(a).Implements(sized), reflect.TypeOf(&c).Implements(sized), reflect.TypeOf(c).Implements(sized), reflect.TypeOf(K{}).Implements(sized), reflect.TypeOf(a).NumMethod())
	var keep lib.Sized = a
	fmt.Println(keep == s1, lib.SizeOf(Q{v}))
}
