package main

// A named pointer type's Type word packed into an interface header (packEFace) with a nil Data word and with a
// live one, and the Data word unpacked from a named pointer held in an interface. In Go a named pointer `type P *T`
// IS a pointer: its Data word is the pointer itself, nil or the pointee's address, exactly as for *T.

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

type pair struct {
	A int
	b string
}

type P *pair

type Q *int

// A named pointer to an array: reflect reads the array's length through it.
type PA *[4]int

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	p := pair{A: 3, b: "x"}
	pp := &p
	var np P
	pWord := unpackEFace(np).rtype
	starWord := unpackEFace(pp).rtype

	try("1 direct P(nil) in any", func() string {
		var v any = np
		q, ok := v.(P)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil)
	})
	try("2 P type word, nil Data", func() string {
		v := packEFace(pWord, nil)
		q, ok := v.(P)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil)
	})
	try("3 P type word, nil Data, %T", func() string {
		return fmt.Sprintf("%T %v", packEFace(pWord, nil), packEFace(pWord, nil) == nil)
	})
	try("4 P type word, nil Data, not *pair", func() string {
		_, ok := packEFace(pWord, nil).(*pair)
		return fmt.Sprint(ok)
	})
	try("5 P type word, live Data", func() string {
		v := packEFace(pWord, unsafe.Pointer(pp))
		q, ok := v.(P)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (*pair)(q) == pp, " ", q.A)
	})
	try("6 P type word, live Data, write", func() string {
		q := packEFace(pWord, unsafe.Pointer(pp)).(P)
		q.A = 8
		return fmt.Sprint(p.A)
	})
	try("7 P type word, live Data, reflect Elem", func() string {
		v := reflect.ValueOf(packEFace(pWord, unsafe.Pointer(pp)))
		return fmt.Sprint(v.Kind(), " ", v.Type(), " ", v.Elem().Field(0).Int())
	})
	try("8 *pair type word, live Data (control)", func() string {
		v := packEFace(starWord, unsafe.Pointer(pp))
		q, ok := v.(*pair)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == pp)
	})
	try("9 unpack P(pp) Data is pp", func() string {
		return fmt.Sprint(unpackEFace(P(pp)).data == unsafe.Pointer(pp))
	})
	try("10 unpack P(nil) Data is nil", func() string {
		return fmt.Sprint(unpackEFace(np).data == nil)
	})

	// The same family over a named pointer to a non-struct pointee.
	n := 5
	ip := &n
	var nq Q
	qWord := unpackEFace(nq).rtype

	try("11 Q type word, nil Data", func() string {
		v := packEFace(qWord, nil)
		q, ok := v.(Q)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil)
	})
	try("12 Q type word, live Data", func() string {
		v := packEFace(qWord, unsafe.Pointer(ip))
		q, ok := v.(Q)
		*q = 9
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (*int)(q) == ip, " ", n)
	})
	try("13 unpack Q(ip) Data is ip", func() string {
		return fmt.Sprint(unpackEFace(Q(ip)).data == unsafe.Pointer(ip))
	})

	// A named pointer to an array.
	arr := [4]int{1, 2, 3, 4}
	var na PA
	paWord := unpackEFace(na).rtype

	try("14 PA type word, nil Data", func() string {
		v := packEFace(paWord, nil)
		q, ok := v.(PA)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil, " ", reflect.TypeOf(v).Elem().Len())
	})
	try("15 PA type word, live Data", func() string {
		q, ok := packEFace(paWord, unsafe.Pointer(&arr)).(PA)
		q[2] = 30
		return fmt.Sprint(ok, " ", (*[4]int)(q) == &arr, " ", arr[2], " ", unpackEFace(PA(&arr)).data == unsafe.Pointer(&arr))
	})
}
