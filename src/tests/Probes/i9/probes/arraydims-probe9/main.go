// probe9: reflect.NewAt over a pointer taken three ways, under Go and under go2cs.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func dataOf(obj interface{}) unsafe.Pointer { return (*eface)(unsafe.Pointer(&obj)).data }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	m := map[string]int{"a": 1}
	n := 42
	s := []int{1, 2}
	mt, it, st := reflect.TypeOf(m), reflect.TypeOf(n), reflect.TypeOf(s)
	try("1 map via unsafe.Pointer(&m)", func() string { return fmt.Sprint(reflect.NewAt(mt, unsafe.Pointer(&m)).Elem().Interface()) })
	try("2 map via header data of &m", func() string { return fmt.Sprint(reflect.NewAt(mt, dataOf(&m)).Elem().Interface()) })
	try("3 int via header data of &n", func() string { return fmt.Sprint(reflect.NewAt(it, dataOf(&n)).Elem().Interface()) })
	try("4 slice via header data of &s", func() string { return fmt.Sprint(reflect.NewAt(st, dataOf(&s)).Elem().Interface()) })
	try("5 map via header data of reflect.New", func() string {
		p := reflect.New(mt)
		p.Elem().Set(reflect.ValueOf(m))
		return fmt.Sprint(reflect.NewAt(mt, dataOf(p.Interface())).Elem().Interface())
	})
	try("6 map write via header data of &m", func() string {
		reflect.NewAt(mt, dataOf(&m)).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
		return fmt.Sprint(m)
	})
	try("7 int write via header data of &n", func() string {
		reflect.NewAt(it, dataOf(&n)).Elem().SetInt(7)
		return fmt.Sprint(n)
	})
	try("8 map via Addr().UnsafePointer()", func() string {
		return fmt.Sprint(reflect.NewAt(mt, reflect.ValueOf(&m).Elem().Addr().UnsafePointer()).Elem().Interface())
	})
}
