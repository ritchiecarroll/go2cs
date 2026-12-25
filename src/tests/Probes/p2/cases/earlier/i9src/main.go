package main

// reflect2 step 2's stop: the type word of a *[][2]byte value against the word reflect.PtrTo gives, door by door.

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj any) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func packEFace(rtype, data unsafe.Pointer) (i any) {
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

// wordOf is reflect2's rtypeOf: a reflect.Type's own Data word.
func wordOf(t reflect.Type) unsafe.Pointer {
	return unpackEFace(t).data
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

// row reports v's dynamic type and whether its header's type word is the word reflect gives for want.
func row(v any, want reflect.Type) string {
	return fmt.Sprint(reflect.TypeOf(v), " word==", unpackEFace(v).rtype == wordOf(want))
}

func main() {
	sa := reflect.TypeOf([][2]byte{})
	psa := reflect.PtrTo(sa)
	a2 := reflect.TypeOf([2]byte{})

	try("1 control: [][2]byte by value", func() string { return row([][2]byte{{1, 2}}, sa) })
	try("1b control: [][2]byte{} empty by value", func() string { return row([][2]byte{}, sa) })
	try("1c control: [][2]byte(nil) by value", func() string { return row([][2]byte(nil), sa) })
	try("2 control: [2]byte by value", func() string { return row([2]byte{1, 2}, a2) })
	try("3 *[2]byte (depth 1)", func() string { return row(new([2]byte), reflect.PtrTo(a2)) })
	try("4 *[]byte (no array)", func() string { return row(new([]byte), reflect.PtrTo(reflect.TypeOf([]byte{}))) })
	try("5 *[][2]byte from new", func() string { return row(new([][2]byte), psa) })
	try("6 *[][2]byte from &literal", func() string { return row(&[][2]byte{{1, 2}}, psa) })
	try("7 *[][2]byte from reflect.New", func() string { return row(reflect.New(sa).Interface(), psa) })
	try("8 reflect.New, asserted, re-boxed", func() string {
		p := reflect.New(sa).Interface().(*[][2]byte)
		return row(p, psa)
	})
	try("9 packEFace(PtrTo word, Data), asserted, re-boxed (fork MakeSlice)", func() string {
		v := reflect.New(sa)
		v.Elem().Set(reflect.MakeSlice(sa, 0, 0))
		p := packEFace(wordOf(psa), unpackEFace(v.Interface()).data).(*[][2]byte)
		return row(p, psa)
	})
	try("10 *[]([2]byte) spelled with parens", func() string { return row(new([]([2]byte)), psa) })
	try("11 [][2]byte element type through reflect", func() string { return fmt.Sprint(sa.Elem(), " ", sa.Elem().Len(), " ", psa.Elem().Elem().Len()) })
}
