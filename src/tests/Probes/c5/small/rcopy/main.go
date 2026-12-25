package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct{ rtype, data unsafe.Pointer }

func main() {
	s := []int{1, 2, 3, 4}
	reflect.Copy(reflect.ValueOf(s[1:]), reflect.ValueOf(s))
	fmt.Println(s)
	m := reflect.MakeMap(reflect.TypeOf(map[string][3]int{}))
	fmt.Println(m.Type())
	var a, b any = 1, "x"
	ea, eb := (*eface)(unsafe.Pointer(&a)), (*eface)(unsafe.Pointer(&b))
	ea.rtype = eb.rtype
	ea.data = eb.data
	fmt.Println(a)
}
