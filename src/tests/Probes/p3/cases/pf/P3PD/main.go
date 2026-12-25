package main

import (
	"fmt"
	"reflect"

	"P3PD/lib"
)

// 1. One library struct and a method of the field's name on the struct itself: the method is nearer.
type oneM struct{ lib.Two }

func (oneM) X() string { return "oneM.X" }

// 2. Two library structs whose X is at two and at three, and the struct's own method X.
type twoThreeM struct {
	lib.Two
	lib.Three
}

func (twoThreeM) X() string { return "twoThreeM.X" }

// 3. The same, the method X promoted from an embed of the program's at one.
type mx struct{}

func (mx) X() string { return "mx.X" }

type twoThreeE struct {
	lib.Two
	lib.Three
	mx
}

// 4. Two library structs, X never selected through the struct (a tie in today's ranking), Y selected through one.
type twoThreeQuiet struct {
	lib.Two
	lib.Three
}

// 5. The struct's own field of the library embed's name.
type MapArgs struct{ Z int }
type ownEmbedName struct {
	lib.Far
	MapArgs
}

// 6. reflect over P2's shape.
type inner struct{ Name string }
type near struct{ inner }
type both struct {
	lib.Far
	near
}

// 7. The struct that embeds both, embedded again; and its pointer.
type outer struct{ both }
type pouter struct{ *both }

// 8. A struct literal, a copy and a comparison over the shape.
func main() {
	var o oneM
	o.Two.X = 1
	fmt.Println("1", o.X(), o.Two.X, o.Y)

	var t twoThreeM
	t.Two.X, t.Three.X = 2, 3
	fmt.Println("2", t.X(), t.Two.X, t.Three.X)

	var e twoThreeE
	e.Two.X, e.Three.X = 2, 3
	fmt.Println("3", e.X(), e.Two.X, e.Three.X)

	var q twoThreeQuiet
	q.Two.X, q.Three.X = 4, 5
	q.Two.Y = 6
	q.Y++
	fmt.Println("4", q.Two.X, q.Three.X, q.Y, q.Two.Y, q.Three.Y)

	var n ownEmbedName
	n.MapArgs.Z = 1
	n.Far.MapArgs.Name = "far"
	n.Z++
	fmt.Println("5", n.MapArgs.Z, n.Z, n.Name, n.Far.MapArgs.Name)

	b := both{Far: lib.Far{MapArgs: lib.MapArgs{Args: lib.Args{Name: "far"}}}, near: near{inner{"near"}}}
	f, ok := reflect.TypeOf(b).FieldByName("Name")
	fmt.Println("6", f.Index, ok, reflect.ValueOf(b).FieldByName("Name"), reflect.TypeOf(b).NumField())
	c := b
	c.Name = "copy"
	fmt.Println("8", b.Name, c.Name, b == c, c.Far == b.Far, fmt.Sprintf("%+v", c))

	var ou outer
	ou.both = b
	ou.Name += " w"
	po := pouter{&ou.both}
	po.Name += "!"
	fmt.Println("7", ou.Name, ou.both.near.Name, ou.both.Far.Name, po.Name, b.Name)
}
