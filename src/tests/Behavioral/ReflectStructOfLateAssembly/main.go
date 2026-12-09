// ReflectStructOfLateAssembly guards reflect.StructOf's answer for a struct type declared only in a package whose code
// has not run yet. Go's StructOf returns the binary's own type when the program declares one with the same fields, so
// the type StructOf builds here equals the type of lateshapes.Make()'s result, even though StructOf is called first.
// structofinit's init calls StructOf for a type only zinit declares, before zinit's init runs: the output's first two
// lines show the two inits in Go's order, so finding zinit's type must not run zinit's init early.
package main

import (
	"fmt"
	"reflect"

	"go/lateshapes"
	"go/structofinit"
	"go/zinit"
)

func main() {
	fmt.Println("main")
	st := reflect.StructOf([]reflect.StructField{{Name: "LateField7", Type: reflect.TypeOf(0)}})
	pt := reflect.StructOf([]reflect.StructField{
		{Name: "A", Type: reflect.TypeOf(""), Tag: `json:"a"`},
		{Name: "b", PkgPath: "go/lateshapes", Type: reflect.TypeOf(0)},
	})
	fmt.Println("before the call:", st.String())
	fmt.Println("make:", late(st))
	fmt.Println("pair:", latePair(pt))
	fmt.Println("init order:", reflect.TypeOf(zinit.Make()) == structofinit.Built)
}

// late is a separate function, so the library's code runs only after StructOf has answered. main writes neither
// struct type itself: lateshapes is the only package that declares them. //go:noinline keeps them out of main in every
// build configuration, so no compile of main can load lateshapes early.
//
//go:noinline
func late(st reflect.Type) string {
	v := lateshapes.Make()
	return fmt.Sprint(reflect.TypeOf(v) == st, " ", v.LateField7)
}

//go:noinline
func latePair(pt reflect.Type) string {
	v := lateshapes.Pair()
	return fmt.Sprint(reflect.TypeOf(v) == pt, " ", v.A)
}
