// Guards two generic shapes a consumer reaches in a foreign package (NOTE4):
// a generic defined type over a basic type, whose C# declaration must carry its
// type parameters and constraints (CS0308 otherwise), and a generic struct that
// promotes a pointer-receiver method through an embedded pointer, whose value
// adapter must match the method's receiver against the open generic type
// (CS1620 otherwise). A generic struct whose own method shadows its embedded
// interface's method must forward to its own method across the package boundary,
// or the interface call answers with the embedded one.
package main

import (
	"fmt"

	"GenericDefinedForeignShapes/gdlib"
)

type user struct{}

// MID and MIntID are defined in this package over a foreign generic defined type.
type MID[T any] gdlib.ID[T]

type MIntID gdlib.ID[int]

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
}
