package main

import (
	"errors"
	"fmt"
	"reflect"

	myerr "example/q4/error"
	"example/q4/error/code"
	anym "example/q4/map/any"
	"example/q4/string/conv"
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
