// GenericFieldNamedLikeTypeParam guards a generic struct whose fields are named like its type parameters
// (`type Pair[K comparable, V any] struct{ K K; V V }`). C# declares a type parameter in the type's member
// space, so a field of the same name was CS0102; the field takes the Δ rename a field named like its struct
// takes, at its declaration and at every access, keyed literal, promotion and value-clone stamp, while
// reflection still reports the Go name. A field named like ANOTHER type's parameter is the near miss.
package main

import (
	"fmt"
	"reflect"
)

type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[K, V]) String() string { return fmt.Sprint(p.K, "=", p.V) }

// Outer promotes Pair's K and V.
type Outer struct {
	Pair[string, int]
	N int
}

// SP is defined over an instantiation: its fields keep Pair's renamed names.
type SP Pair[string, int]

// Arr's array field is value-cloned on copy.
type Arr[A any] struct{ A [2]A }

// Near miss: T is not one of Other's type parameters.
type Other[E any] struct {
	T E
}

func main() {
	p := Pair[string, int]{K: "a", V: 1}
	fmt.Println(p.K, p.V)
	fmt.Println(p)

	pos := Pair[int, bool]{1, true}
	fmt.Println(pos.K, pos.V)

	o := Outer{Pair: p, N: 2}
	o.K = "b"
	fmt.Println(o.K, o.V, o.N)

	sp := SP{K: "s", V: 1}
	sp.V++
	fmt.Println(sp.K, sp.V)

	t := reflect.TypeOf(p)
	fmt.Println(t.Field(0).Name, t.Field(1).Name)
	fmt.Printf("%+v\n", Other[int]{T: 5})

	a := Arr[int]{A: [2]int{1, 2}}
	b := a
	b.A[0] = 9
	fmt.Println(a.A, b.A)

	m := map[Pair[int, int]]string{{K: 1, V: 2}: "x"}
	fmt.Println(m[Pair[int, int]{1, 2}])

	ptr := &Pair[string, string]{K: "k"}
	ptr.V = "v"
	fmt.Println(*ptr)
}
