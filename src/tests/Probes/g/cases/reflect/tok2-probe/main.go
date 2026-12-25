// Promoted-field identity, decomposed (COORD 2026-10-12 sizing). Three spellings of one Go address: converted code's
// flat promoted &o.X, the nested &o.Inner.X, and reflect's FieldByName("X").Addr(). Go: every comparison is true.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Inner struct{ W, X int }

type Outer struct {
	Y int
	Inner
}

func main() {
	var o Outer
	flat, nested := &o.X, &o.Inner.X
	rx := reflect.ValueOf(&o).Elem().FieldByName("X").Addr().Interface().(*int)
	ri := reflect.ValueOf(&o).Elem().Field(1).Field(1).Addr().Interface().(*int)
	fmt.Println("A ptr: flat==nested", flat == nested, "rx==nested", rx == nested, "rx==flat", rx == flat, "ri==nested", ri == nested, "rx==ri", rx == ri)
	u := func(p *int) uintptr { return uintptr(unsafe.Pointer(p)) }
	fmt.Println("B uintptr: flat==nested", u(flat) == u(nested), "rx==nested", u(rx) == u(nested), "rx==flat", u(rx) == u(flat))
	pr := reflect.ValueOf(&o).Elem().FieldByName("X").Addr().Pointer()
	fmt.Println("C reflect.Pointer: ==u(rx)", pr == u(rx), "==u(nested)", pr == u(nested))
	py := reflect.ValueOf(&o).Elem().FieldByName("Y").Addr().Pointer()
	fmt.Println("C2 plain field reflect.Pointer==u(&o.Y)", py == uintptr(unsafe.Pointer(&o.Y)))
	var s struct{ A, B int }
	ps := reflect.ValueOf(&s).Pointer()
	fmt.Println("C3 struct pointer reflect.Pointer==u(&s)", ps == uintptr(unsafe.Pointer(&s)))
	m := map[*int]string{flat: "flat"}
	_, hitNested := m[nested]
	_, hitReflect := m[rx]
	fmt.Println("D map keyed by flat: nested hits", hitNested, "reflect hits", hitReflect)
}
