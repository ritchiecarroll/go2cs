// A conversion between two struct types of other packages that are DEFINED OVER another type, `lib.Release(p)` with p a
// lib.Press, both `type … Key` (charm.land/bubbletea's KeyPressMsg and KeyReleaseMsg). Neither type has an operator for
// the other in C# (CS0030); the value goes through the type both are written over: `(lib.Release)(lib.Key)p`. Two types
// that end at different structs have those two converted between, and a type of this package over lib's takes the same way.
package main

import (
	"fmt"

	"ForeignDefinedPairConversion/lib"
	"ForeignDefinedPairConversion/other"
	"ForeignDefinedPairConversion/third"
)

type R = lib.Release

type Mine lib.Press

type Deep Mine

type Yours lib.Release

type box struct{ r lib.Release }

var global = lib.Release(lib.Press{Code: 1, Text: "global"})

func take(r lib.Release) string { return r.String() }

func give(p lib.Press) lib.Release { return lib.Release(p) }

func main() {
	p := lib.Press{Code: 2, Text: "p"}
	r := lib.Release(p)
	r.Code = 9
	fmt.Println("copy:", r, r.Code, p.Code)
	fmt.Println("places:", take(lib.Release(p)), give(p), global, box{r: lib.Release(p)}.r, R(p))
	fmt.Println("selected:", lib.Release(p).String(), lib.Release(p).Text, lib.Release(p) == lib.Release(p))
	fmt.Println("longer:", lib.Long(p), lib.Press(lib.Long(p)), lib.Long(lib.Key{Text: "k"}), lib.Key(lib.Long(p)))
	fmt.Println("different structs:", other.Event(p), lib.Long(other.Event{Text: "e"}), lib.Release(other.Key{Text: "o"}), other.Key(lib.Long(p)).Text)
	fmt.Println("once:", lib.Release(lib.Next()), lib.Next().Code)

	a := lib.A(third.New(3))
	pa := &a
	b := lib.B(a)
	bs := []lib.B{lib.B(*pa), lib.B(a)}
	b.Cells[0] = 100
	bs[0].Cells[1] = 7
	fmt.Println("array:", b.First(), bs[0].Cells, bs[1].Cells, a.Cells, lib.B(a).First(), lib.B(a).Note())

	m := map[lib.Release]int{lib.Release(p): 1}
	m[lib.Release(p)]++
	var i any = lib.Release(p)
	_, isPress := i.(lib.Press)
	fmt.Printf("map and interface: %d %d %T %v\n", len(m), m[r]+m[lib.Release(p)], i, isPress)

	x := Mine{Code: 1, Text: "x"}
	d := Deep(x)
	d.Text = "d"
	fmt.Println("own over lib's:", lib.Release(x), lib.Press(x), lib.Key(x), lib.Release(d), lib.Long(d), other.Event(d))
	fmt.Println("and back:", Mine(lib.Release(p)).Text, Deep(lib.Long(p)).Text, Mine(lib.Key{Code: 4}).Code, Yours(x).Text, Mine(Yours(d)).Text, x.Text)
}
