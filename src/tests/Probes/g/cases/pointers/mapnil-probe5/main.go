package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	typ  unsafe.Pointer
	data unsafe.Pointer
}

func main() {
	m := map[string]int{"a": 1}
	var a any = m
	w := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	d := (*eface)(unsafe.Pointer(&a)).data
	r := reflect.ValueOf(m).Pointer()
	fmt.Println("map: word==data", w == d, "word==reflect", uintptr(w) == r)

	c := make(chan int)
	var b any = c
	cw := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	cd := (*eface)(unsafe.Pointer(&b)).data
	fmt.Println("chan: word==data", cw == cd, "word==reflect", uintptr(cw) == reflect.ValueOf(c).Pointer())

	var nm map[string]int
	var na any = nm
	fmt.Println("nil map: word nil", *(*unsafe.Pointer)(unsafe.Pointer(&nm)) == nil, "data nil", (*eface)(unsafe.Pointer(&na)).data == nil)
}
