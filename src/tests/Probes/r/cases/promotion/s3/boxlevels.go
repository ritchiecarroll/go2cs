package main

import (
	"fmt"
	"reflect"

	"PromotedForeignDepth/lib"
)

// A pointer method that takes the address of its receiver's field is in the method set of the pointer to a struct that
// embeds lib.Meter at any depth. No value here is converted to an interface that has the method, so only an assertion,
// reflect and fmt look for it.
type Level1 struct{ lib.Meter }
type Level2 struct{ Level1 }
type Level3 struct{ Level2 }

// The same below a struct of lib that embeds it.
type Over1 struct{ lib.Held }
type Over2 struct{ Over1 }

// A pointer embed on the path puts the method in the value's method set too.
type Pointer1 struct{ *lib.Meter }
type Pointer2 struct{ Pointer1 }
type PointerAbove struct{ *Level2 }
type PointerBetween struct{ PointerAbove }

// The same from this package.
type dial struct{ s string }

var lastDial *string

func (d *dial) Decode() string { lastDial = &d.s; return "dial" + *lastDial }
func (d *dial) String() string { lastDial = &d.s; return "<dial" + *lastDial + ">" }

type Own1 struct{ dial }
type Own2 struct{ Own1 }
type Own3 struct{ Own2 }

// Beside another embed with other methods.
type Beside struct {
	Level2
	X int
	lib.Mid
}

func method(name string, v any) {
	d, ok := v.(interface{ Decode() string })
	t := reflect.TypeOf(v)
	_, has := t.MethodByName("Decode")
	fmt.Print(name, " ", ok, " ", has, " ", t.NumMethod())
	if ok {
		fmt.Print(" ", d.Decode())
	}
	if has {
		fmt.Print(" ", reflect.ValueOf(v).MethodByName("Decode").Call(nil)[0])
	}
	_, prints := v.(fmt.Stringer)
	fmt.Print(" ", prints)
	if prints {
		fmt.Printf(" %v", v)
	}
	fmt.Println()
}

func boxLevels() {
	method("Level1", Level1{})
	method("&Level1", &Level1{})
	method("Level2", Level2{})
	method("&Level2", &Level2{})
	method("&Level3", &Level3{})
	method("&Over1", &Over1{})
	method("&Over2", &Over2{})
	method("Pointer1", Pointer1{&lib.Meter{}})
	method("Pointer2", Pointer2{Pointer1{&lib.Meter{}}})
	method("&Pointer2", &Pointer2{Pointer1{&lib.Meter{}}})
	method("PointerAbove", PointerAbove{&Level2{}})
	method("&PointerBetween", &PointerBetween{PointerAbove{&Level2{}}})
	method("&Own1", &Own1{})
	method("Own2", Own2{})
	method("&Own2", &Own2{})
	method("&Own3", &Own3{})
	method("&Beside", &Beside{})

	// The method writes the struct's own field, whichever way it is reached.
	var l Level3
	any(&l).(interface{ Set(string) }).Set("/set")
	fmt.Println(l.Decode(), any(&l).(interface{ Decode() string }).Decode())
	reflect.ValueOf(&l).MethodByName("Set").Call([]reflect.Value{reflect.ValueOf("/reflect")})
	fmt.Println(l.Decode(), l.String())
}
