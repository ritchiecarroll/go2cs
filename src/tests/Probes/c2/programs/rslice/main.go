package main

import (
	"fmt"
	"reflect"
)

type list []int

func (l list) String() string { return fmt.Sprint(len(l), " numbers") }

func main() {
	v := reflect.ValueOf(list{1, 2, 3})
	fmt.Println(v.Slice(0, 2).Type(), v.Slice3(0, 2, 2).Type())
	fmt.Println(v.Slice(0, 2).Interface())
	fmt.Printf("%q\n", reflect.TypeOf(struct{ a int }{}).PkgPath())
}
