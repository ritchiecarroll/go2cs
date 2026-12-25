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

func unpackEFace(obj any) *eface { return (*eface)(unsafe.Pointer(&obj)) }

func packEFace(rtype, data unsafe.Pointer) (i any) {
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

type named struct{ A int }

func main() {
	rw := unpackEFace(reflect.TypeOf(0)).rtype
	typeOf := func(word unsafe.Pointer) reflect.Type { return packEFace(rw, word).(reflect.Type) }
	n := 1
	cases := []any{42, &n, map[string]int{}, named{}, "s", []byte(nil)}
	for _, v := range cases {
		t := typeOf(unpackEFace(v).rtype)
		fmt.Printf("%v: packed==TypeOf %v; packed==packed %v; any(packed)==any(TypeOf) %v; mapkey %v\n",
			reflect.TypeOf(v), t == reflect.TypeOf(v), t == typeOf(unpackEFace(v).rtype),
			any(t) == any(reflect.TypeOf(v)), map[reflect.Type]int{reflect.TypeOf(v): 1}[t])
	}
	t := typeOf(unpackEFace(named{}).rtype)
	fmt.Println(t.Name(), t.NumField(), t.Field(0).Name, reflect.New(t).Elem().Type() == reflect.TypeOf(named{}))
	fmt.Println(unpackEFace(t).data == unpackEFace(reflect.TypeOf(named{})).data)
}
