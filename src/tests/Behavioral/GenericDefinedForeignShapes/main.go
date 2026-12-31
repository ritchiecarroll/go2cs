// Guards two generic shapes a consumer reaches in a foreign package (NOTE4):
// a generic defined type over a basic type, whose C# declaration must carry its
// type parameters and constraints (CS0308 otherwise), and a generic struct that
// promotes a pointer-receiver method through an embedded pointer, whose value
// adapter must match the method's receiver against the open generic type
// (CS1620 otherwise). A generic struct whose own method shadows its embedded
// interface's method must forward to its own method across the package boundary,
// or the interface call answers with the embedded one. A conversion between generic
// defined basic types of different packages, where neither is the other's written
// base, hops through the underlying number and records no conversion operator,
// which no generic operand can host (CS0264, CS0556, CS0246 otherwise). A type
// written over a parenthesized base is declared as its unparenthesized twin is
// (CS8124 otherwise).
package main

import (
	"fmt"

	"GenericDefinedForeignShapes/gdlib"
	"GenericDefinedForeignShapes/gdmid"
)

type user struct{}

// MID and MIntID are defined in this package over a foreign generic defined type.
type MID[T any] gdlib.ID[T]

type MIntID gdlib.ID[int]

// MU, MD and Top convert to and from instantiations of gdlib.ID, which is neither
// their written base nor written over them.
type MU[T any] gdlib.UID[T]

type MD[T any] int

type Top[T any] gdmid.MidID[T]

// MP is a non-generic local defined type, converted to and from an instantiation.
type MP int

// toID converts inside a generic function, where the pair is written in T.
func toID[T any](m MU[T]) gdlib.ID[T] { return gdlib.ID[T](m) }

// PID, PG and PL are written over parenthesized bases, which Go reads as grouping.
type PID (gdlib.ID[int])

type PG[T any] (gdlib.ID[T])

type PL (int)

func main() {
	id := gdlib.First[user]()
	fmt.Println(id, id.Next(), int(id.Next().Next()))

	a := gdlib.ID[user](5)
	b := a.Next()
	fmt.Println(a, b, a < b, b-a, int(b)*2)
	seen := map[gdlib.ID[user]]bool{a: true}
	fmt.Println(seen[a], seen[b])

	k := gdlib.Key[int, string]("x")
	var s fmt.Stringer = k
	fmt.Println(s.String(), k+"y", len(k))
	fmt.Println(gdlib.Grow[int8](3, 4))

	var c gdlib.Code[user] = 1
	c.Bump()
	fmt.Println(c, c.String())
	var st fmt.Stringer = &c
	fmt.Println(st)

	v := gdlib.ViaPtr[int]{Inner: &gdlib.Inner{S: "x"}, V: 7}
	var n gdlib.Namer = v
	fmt.Println(n.Name(), v.V)
	v.Inner.S = "y"
	fmt.Println(n.Name())

	w := gdlib.NewW(7)
	var wn gdlib.Namer = w
	fmt.Println(wn.Name(), w.Name(), w.Namer.Name())

	u := gdlib.UID[user](4)
	fmt.Println(u, u.Int(), int(u)+1, gdlib.ID[user](u).Next(), u+2)
	uk := gdlib.UKey[int, string]("k")
	fmt.Println(string(uk)+"!", len(uk), gdlib.Key[int, string](uk).String())
	ii := gdlib.IntID(9)
	fmt.Println(ii, int(ii), gdlib.ID[int](ii).Next())
	m := MID[user](id)
	fmt.Println(m, int(m)*3, m < MID[user](7))
	mi := MIntID(gdlib.First[int]())
	fmt.Println(mi+1, int(mi))
	mu := MU[user](3)
	fmt.Println(gdlib.ID[user](mu), MID[user](gdlib.UID[user](11)))
	md := MD[user](2)
	fmt.Println(gdlib.ID[user](md), MD[user](gdlib.ID[user](8)))
	t := Top[string](5)
	fmt.Println(gdlib.ID[string](t), Top[string](gdlib.ID[string](6)))
	mp := MP(4)
	fmt.Println(gdlib.ID[user](mp), MP(gdlib.ID[user](9)), toID(MU[int](7)), toID(MU[user](8)).Next())
	fmt.Println(MD[int](MU[int](3)), MD[string](MD[int](5)), MP(MD[int](6)))
	type PF (float64)
	fmt.Println(PID(3)+1, int(PID(3)), PG[user](4), int(PG[user](4))*2, PL(5)+PL(1), PF(1.5)*2)
	parenthesizedTypeArguments()
}

type box[T any] struct{ v T }

func (b box[T]) get() T { return b.v }

type entry[K comparable, V any] struct {
	k K
	v V
}

type holdsBox struct{ box[(int)] }

func typeNames[K comparable, V any]() string {
	var k *K
	var v *V
	return fmt.Sprintf("%T %T", k, v)
}

func same[T any](x T) T { return x }

// parenthesizedTypeArguments writes type arguments in parentheses, which group and do nothing else.
func parenthesizedTypeArguments() {
	a := box[(int)]{1}
	fmt.Println(a.get(), box[(func([3]int))]{}.v == nil, box[(<-chan int)]{}.v == nil, box[(*int)]{}.v == nil)
	fmt.Println(entry[(string), (*int)]{k: "k"}.k, entry[(int), (box[(string)])]{1, box[string]{"w"}})
	fmt.Println(typeNames[(string), ([]int)](), typeNames[(chan int), (func(int) string)]())
	double := same[(int)]
	fmt.Println(double(5), same[(string)]("s"), same[(gdlib.ID[(int)])](6).Next())
	var h holdsBox
	h.v = 6
	fmt.Println(h, new(box[(bool)]).v)
	var x any = a
	_, isInt := x.(box[(int)])
	_, isString := x.(box[(string)])
	fmt.Println(isInt, isString)
	switch y := x.(type) {
	case box[(string)]:
		fmt.Println("string", y)
	case *box[(int)], box[(int)]:
		fmt.Println("int", y)
	}
	xs, i := []int{7, 8}, 1
	fmt.Println(xs[(i)], map[string]int{"a": 9}[("a")])
}
