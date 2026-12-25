// Review probe: reflect.NewAt given a nil pointer that began as the nil literal or as a typed nil, and what protobuf
// style code does with the result.
package main

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"unsafe"
)

type Q struct {
	N    int
	Name string
}

func (q *Q) Label() string {
	if q == nil {
		return "nil Q"
	}
	return "Q " + q.Name
}

type Msg interface{ Label() string }

type holder struct {
	p *Q
	m map[string]*Q
	s []*Q
}

func litQ() *Q { return nil }

func zero[P any]() P {
	var z P
	return z
}

type pointer struct{ p unsafe.Pointer }

func pointerOf(v reflect.Value) pointer { return pointer{p: v.UnsafePointer()} }

func (p pointer) AsValueOf(t reflect.Type) reflect.Value { return reflect.NewAt(t, p.p) }

func show(tag string, v reflect.Value) {
	fmt.Println(tag, v.Type(), v.IsNil(), v.Interface() == nil, v.Interface().(*Q) == nil, v.Interface().(*Q).Label())
}

func main() {
	t := reflect.TypeOf(Q{})
	var q1 *Q = nil
	show("01", reflect.NewAt(t, unsafe.Pointer(q1)))
	show("02", reflect.NewAt(t, unsafe.Pointer((*Q)(nil))))
	show("03", reflect.NewAt(t, unsafe.Pointer(litQ())))
	h := holder{p: nil, m: map[string]*Q{"a": nil}, s: []*Q{nil}}
	show("04", reflect.NewAt(t, unsafe.Pointer(h.p)))
	show("05", reflect.NewAt(t, unsafe.Pointer(h.m["a"])))
	show("06", reflect.NewAt(t, unsafe.Pointer(h.m["missing"])))
	show("07", reflect.NewAt(t, unsafe.Pointer(h.s[0])))
	q2 := &Q{N: 1}
	q2 = nil
	show("08", reflect.NewAt(t, unsafe.Pointer(q2)))
	var m Msg = (*Q)(nil)
	show("09", reflect.NewAt(t, unsafe.Pointer(m.(*Q))))
	show("10", reflect.NewAt(t, reflect.ValueOf(m).UnsafePointer()))
	show("11", pointerOf(reflect.ValueOf(m)).AsValueOf(t))
	show("12", reflect.NewAt(t, unsafe.Pointer(reflect.Zero(reflect.TypeOf(q1)).Interface().(*Q))))
	show("13", reflect.NewAt(t, unsafe.Pointer(zero[*Q]())))
	var ap atomic.Pointer[Q]
	show("14", reflect.NewAt(t, unsafe.Pointer(ap.Load())))
	var up unsafe.Pointer = nil
	show("15", reflect.NewAt(t, up))
	up = unsafe.Pointer(q1)
	show("16", reflect.NewAt(t, up))
	show("17", reflect.NewAt(t, atomic.LoadPointer(&up)))
	var nilSlice []byte
	b := reflect.NewAt(reflect.TypeOf(byte(0)), unsafe.Pointer(unsafe.SliceData(nilSlice)))
	sd := reflect.NewAt(reflect.TypeOf(byte(0)), unsafe.Pointer(unsafe.StringData("")))
	fmt.Println("18", b.IsNil(), b.Type(), sd.Type())
	var ip *int = nil
	iv := reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(ip))
	fmt.Println("19", iv.IsNil(), iv.Type(), iv.Interface().(*int) == nil)
	// A live pointer after the nil ones still aliases.
	q3 := &Q{N: 3, Name: "three"}
	lv := reflect.NewAt(t, unsafe.Pointer(q3))
	lv.Elem().Field(0).SetInt(30)
	fmt.Println("20", lv.IsNil(), q3.N, lv.Interface().(*Q) == q3)
	var mm Msg = q3
	fmt.Println("21", pointerOf(reflect.ValueOf(mm)).AsValueOf(t).Interface().(*Q) == q3)
}
