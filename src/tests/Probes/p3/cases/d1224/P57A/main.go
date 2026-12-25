package main

import (
	"fmt"
	"reflect"
)

type impl struct{}

func (impl) M() int { return 1 }

var first any = []interface{ M() int }{impl{}}

func isAnonSlice(v any) bool {
	_, ok := v.([]interface{ M() int })
	return ok
}

func named() {
	type local interface{ M() int }
	var x local = impl{}
	fmt.Println(reflect.TypeOf(&x).Elem(), reflect.TypeOf([]local{x}), isAnonSlice([]local{x}))
}

func main() {
	fmt.Println(isAnonSlice(first))
	named()
	var y interface{ M() int } = impl{}
	s := []interface{ M() int }{y}
	fmt.Println(reflect.TypeOf(&y).Elem(), reflect.TypeOf(s), isAnonSlice(s))
}
