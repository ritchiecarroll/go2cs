package main

import (
	"fmt"
	"probe/lib"
	"reflect"
)

type t struct{}

func (t) Elem() string { return "t.Elem" }
func (t) elem() string { return "t.elem" }

type m1 struct{ t }
type m2 struct{ m1 }

type A struct{ lib.Hold; m1 }  // field 2, method 2: tie
type B struct{ lib.Hold; m2 }  // field 2, method 3: field hides
type D struct{ lib.Hold2; m2 } // field 3, method 3: tie
type C1 struct{ lib.Hold; t }  // method 1 wins
type C2 struct{ lib.Hold2; m1 } // method 2 beats field 3

type elemer interface{ Elem() string }

func n(v any) int { return reflect.TypeOf(v).NumMethod() }
func is(v any) bool { _, ok := v.(elemer); return ok }

func main() {
	fmt.Println("A", n(A{}), is(A{}), A{}.elem())
	fmt.Println("B", n(B{}), is(B{}), B{}.elem())
	fmt.Println("D", n(D{}), is(D{}), D{}.elem())
	fmt.Println("C1", n(C1{}), is(C1{}), C1{}.Elem())
	fmt.Println("C2", n(C2{}), is(C2{}), C2{}.Elem())
	var b B
	b.Elem = 7 // the promoted lib field
	fmt.Println("B.Elem field", b.Elem)
}
