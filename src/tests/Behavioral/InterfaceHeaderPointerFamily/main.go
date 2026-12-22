package main

// An interface's Data word and reflect's pointers are one pointer family, as they are in Go. A pointer read off an
// interface header (`(*eface)(unsafe.Pointer(&i)).data`) is a pointer reflect.NewAt reads and writes through, and a
// pointer reflect hands out (Value.UnsafePointer) is a Data word the header takes back. reflect2's fork relies on
// both: it allocates through reflect and reads and writes through the words it unpacks.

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

func dataOf(obj any) unsafe.Pointer {
	return unpackEFace(obj).data
}

type pair struct {
	A int
	b string
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	m := map[string]int{"a": 1}
	n := 42
	s := []int{1, 2}
	p := pair{A: 3, b: "x"}
	mt, it, st, pt := reflect.TypeOf(m), reflect.TypeOf(n), reflect.TypeOf(s), reflect.TypeOf(p)

	// NewAt over a pointer an interface's Data word holds.
	try("NewAt map via unsafe.Pointer(&m)", func() string { return fmt.Sprint(reflect.NewAt(mt, unsafe.Pointer(&m)).Elem().Interface()) })
	try("NewAt map via Data of &m", func() string { return fmt.Sprint(reflect.NewAt(mt, dataOf(&m)).Elem().Interface()) })
	try("NewAt int via Data of &n", func() string { return fmt.Sprint(reflect.NewAt(it, dataOf(&n)).Elem().Interface()) })
	try("NewAt slice via Data of &s", func() string { return fmt.Sprint(reflect.NewAt(st, dataOf(&s)).Elem().Interface()) })
	try("NewAt struct via Data of &p", func() string { return fmt.Sprint(reflect.NewAt(pt, dataOf(&p)).Elem().Field(0).Interface()) })
	try("NewAt map via Data of reflect.New", func() string {
		v := reflect.New(mt)
		v.Elem().Set(reflect.ValueOf(m))
		return fmt.Sprint(reflect.NewAt(mt, dataOf(v.Interface())).Elem().Interface())
	})
	try("NewAt map write via Data of &m", func() string {
		reflect.NewAt(mt, dataOf(&m)).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
		return fmt.Sprint(m)
	})
	try("NewAt int write via Data of &n", func() string {
		reflect.NewAt(it, dataOf(&n)).Elem().SetInt(7)
		return fmt.Sprint(n)
	})
	try("NewAt slice write via Data of &s", func() string {
		reflect.NewAt(st, dataOf(&s)).Elem().Index(1).SetInt(9)
		return fmt.Sprint(s)
	})
	try("NewAt map via Addr().UnsafePointer()", func() string {
		return fmt.Sprint(reflect.NewAt(mt, reflect.ValueOf(&m).Elem().Addr().UnsafePointer()).Elem().Interface())
	})

	// A pointer reflect hands out, packed back as a Data word.
	intPtr := unpackEFace(&n).rtype
	try("pack *int from Value.UnsafePointer", func() string {
		q := packEFace(intPtr, reflect.ValueOf(&n).UnsafePointer()).(*int)
		return fmt.Sprint(q == &n, *q)
	})
	try("pack *int from New(int).UnsafePointer", func() string {
		v := reflect.New(it)
		v.Elem().SetInt(5)
		q := packEFace(intPtr, v.UnsafePointer()).(*int)
		return fmt.Sprint(*q, q == v.Interface().(*int))
	})
	try("pack *pair from Field Addr().UnsafePointer", func() string {
		pp := &p
		q := packEFace(unpackEFace(pp).rtype, reflect.ValueOf(pp).Elem().Addr().UnsafePointer()).(*pair)
		return fmt.Sprint(q == pp, q.A)
	})

	// A nil Data word under a pointer Type word is that type's nil pointer.
	try("pack *int with nil Data", func() string {
		v := packEFace(intPtr, nil)
		q, ok := v.(*int)
		return fmt.Sprint(reflect.TypeOf(v), ok, q == nil)
	})
	try("pack *pair with nil Data", func() string {
		v := packEFace(unpackEFace(&p).rtype, nil)
		return fmt.Sprint(reflect.TypeOf(v), v.(*pair) == nil)
	})

	// A type word is a pointer too: a reflect.Type's own Data word points at the type's descriptor, so a type word
	// packed as the Data of a *rtype Type word is that type (reflect2 rebuilds a reflect.Type from its rtype this way).
	rtypeWord := unpackEFace(reflect.TypeOf(0)).rtype
	try("pack *rtype over int's type word", func() string {
		t := packEFace(rtypeWord, unpackEFace(42).rtype).(reflect.Type)
		return fmt.Sprint(t.String(), " ", t == reflect.TypeOf(0), " ", map[reflect.Type]bool{reflect.TypeOf(0): true}[t])
	})
	try("pack *rtype over *int's type word", func() string {
		return packEFace(rtypeWord, unpackEFace(&n).rtype).(reflect.Type).String()
	})
	try("pack *rtype over a map's type word", func() string {
		t := packEFace(rtypeWord, unpackEFace(m).rtype).(reflect.Type)
		return fmt.Sprint(t.String(), " ", t.Kind(), " ", t.Key(), " ", t.Elem())
	})

	// An unsafe.Pointer held as a Value hands back the pointer it holds: the round trip names what the pointer
	// points at, so it equals the original, whether that is passed directly, held in a variable or a struct field.
	u := unsafe.Pointer(&n)
	type cell struct {
		name string
		p    unsafe.Pointer
	}
	try("UnsafePointer of an unsafe.Pointer Value", func() string {
		got := reflect.ValueOf(u).UnsafePointer()
		var w unsafe.Pointer = u
		c := cell{"x", u}
		return fmt.Sprint(got == u, " ", reflect.ValueOf(w).UnsafePointer() == w, " ", got == c.p, " ", *(*int)(got) == n)
	})

	// Printing an unsafe.Pointer reads it through the same Value, and a pointer rebuilt from its number afterwards is
	// still that pointer: equal to it, the same map key, and readable.
	try("unsafe.Pointer rebuilt after %p", func() string {
		_ = fmt.Sprintf("%p", u)
		q := unsafe.Pointer(uintptr(u))
		return fmt.Sprint(q == u, " ", map[unsafe.Pointer]int{u: 7}[q], " ", *(*int)(q) == n)
	})
	// The same holds for the address of a struct's second field, against both ways to write that address.
	try("UnsafePointer of a field's address", func() string {
		b := unsafe.Pointer(&p.b)
		got := reflect.ValueOf(b).UnsafePointer()
		return fmt.Sprint(got == b, " ", got == unsafe.Add(unsafe.Pointer(&p), unsafe.Offsetof(p.b)))
	})
}
