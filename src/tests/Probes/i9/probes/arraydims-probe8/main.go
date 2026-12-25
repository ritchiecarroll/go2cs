// probe8: what the reflect2 fork's step 2 needs from golib's interface header, under Go and under go2cs.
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

func unpackEFace(obj interface{}) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func packEFace(rtype unsafe.Pointer, data unsafe.Pointer) interface{} {
	var i interface{}
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

type one struct{ P *int }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	try("A nil-map data nil (direct words)", func() string { return fmt.Sprint(unpackEFace(map[int]int(nil)).data == nil) })
	try("A2 one-ptr struct zero data nil", func() string { return fmt.Sprint(unpackEFace(one{}).data == nil) })
	try("A3 nil *int data nil", func() string { return fmt.Sprint(unpackEFace((*int)(nil)).data == nil) })
	try("B type word == TypeOf data", func() string {
		return fmt.Sprint(unpackEFace(42).rtype == unpackEFace(reflect.TypeOf(42)).data)
	})
	try("C word->Type via pack *rtype (int)", func() string {
		rw := unpackEFace(reflect.TypeOf(0)).rtype
		return packEFace(rw, unpackEFace(42).rtype).(reflect.Type).String()
	})
	try("C2 word->Type via pack *rtype (*int)", func() string {
		rw := unpackEFace(reflect.TypeOf(0)).rtype
		return packEFace(rw, unpackEFace(new(int)).rtype).(reflect.Type).String()
	})
	try("C3 word->Type via pack *rtype (map)", func() string {
		rw := unpackEFace(reflect.TypeOf(0)).rtype
		return packEFace(rw, unpackEFace(map[string]int{}).rtype).(reflect.Type).String()
	})
	try("D TypeOf(pack(word, nil)) *int", func() string {
		return reflect.TypeOf(packEFace(unpackEFace(new(int)).rtype, nil)).String()
	})
	try("D2 TypeOf(pack(word, nil)) int", func() string {
		return reflect.TypeOf(packEFace(unpackEFace(42).rtype, nil)).String()
	})
	try("E pack *int round trip", func() string {
		p := new(int)
		*p = 7
		q := packEFace(unpackEFace(p).rtype, unsafe.Pointer(p)).(*int)
		return fmt.Sprint(q == p, *q)
	})
	try("F pack int from ptr to var", func() string {
		v := 42
		return fmt.Sprint(packEFace(unpackEFace(0).rtype, unsafe.Pointer(&v)))
	})
	try("G pack string from ptr to var", func() string {
		s := "hi"
		return fmt.Sprint(packEFace(unpackEFace("").rtype, unsafe.Pointer(&s)))
	})
	try("H PtrTo word == TypeOf(&x) word", func() string {
		return fmt.Sprint(unpackEFace(reflect.PtrTo(reflect.TypeOf(0))).data == unpackEFace(new(int)).rtype)
	})
	try("I pack map from ptr-to-var when not direct", func() string {
		m := map[string]int{"a": 1}
		if unpackEFace(map[int]int(nil)).data == nil {
			return fmt.Sprint(packEFace(unpackEFace(m).rtype, *(*unsafe.Pointer)(unsafe.Pointer(&m))))
		}
		return fmt.Sprint(packEFace(unpackEFace(m).rtype, unsafe.Pointer(&m)))
	})
	try("J reflect.New(t) UnsafePointer pack", func() string {
		p := reflect.New(reflect.TypeOf(0)).UnsafePointer()
		return fmt.Sprint(packEFace(unpackEFace(new(int)).rtype, p).(*int) != nil)
	})
}
