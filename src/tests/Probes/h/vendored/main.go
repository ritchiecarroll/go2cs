package main

import (
	"fmt"
	"reflect"

	"example.com/app/a"
	"example.com/dep"
	"example.com/dep/sub"
)

func main() {
	var s dep.Shape = a.Square{T: dep.T{N: 3}}
	fmt.Println(s, s.Area(), sub.Of(1, "x"))
	fmt.Printf("%T %T %s\n", s, sub.Of(dep.T{}, s), reflect.TypeOf(dep.T{}).PkgPath())
	dep.Hook = func(t dep.T) dep.T { t.N++; return t }
	fmt.Println(dep.Hook(dep.T{N: 1}))
}
