// Folders named error, string and map with a package below them: each is a C# namespace that would hide the type of its name
// from the packages beside it.
package main

import (
	"errors"
	"fmt"
	"reflect"

	myerr "PredeclaredNameFolder/error"
	"PredeclaredNameFolder/error/code"
	anym "PredeclaredNameFolder/map/any"
	"PredeclaredNameFolder/string/conv"
)

func main() {
	err := myerr.New(code.NotFound)
	var e *myerr.E
	fmt.Println(err, errors.As(err, &e), e.C == code.NotFound)
	s, err := conv.Up("a")
	m, err2 := anym.Make(3)
	fmt.Println(s, err, m, err2)
	fmt.Printf("%T %T %T\n", s, m, e.C)
	fmt.Println(reflect.TypeOf(s).PkgPath(), reflect.TypeOf(m).PkgPath(), reflect.TypeOf(e.C).PkgPath(), reflect.TypeOf(*e).PkgPath())
}
