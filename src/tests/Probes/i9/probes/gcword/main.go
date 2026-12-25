package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type S struct{ A, B string }

func dataWord(t reflect.Type) uintptr { return uintptr((*[2]unsafe.Pointer)(unsafe.Pointer(&t))[1]) }
func typeWord(v any) uintptr          { return uintptr((*[2]unsafe.Pointer)(unsafe.Pointer(&v))[0]) }

func main() {
	vals := []any{"", 1, S{}, []int{}, map[string]int{}}
	var d, w []uintptr
	var p []unsafe.Pointer
	for _, v := range vals {
		v := v
		d = append(d, dataWord(reflect.TypeOf(v)))
		w = append(w, typeWord(v))
		p = append(p, (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[0])
	}
	for i := 0; i < 5; i++ {
		runtime.GC()
	}
	for i, v := range vals {
		v := v
		fmt.Printf("%T: data word same %v, type word same %v, held unsafe.Pointer equal %v, reflect.Type equal %v\n", v, dataWord(reflect.TypeOf(v)) == d[i], typeWord(v) == w[i], (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[0] == p[i], reflect.TypeOf(v) == reflect.TypeOf(vals[i]))
	}
}
