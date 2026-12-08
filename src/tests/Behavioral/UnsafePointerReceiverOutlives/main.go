// UnsafePointerReceiverOutlives: `unsafe.Pointer(r)` of a pointer receiver that OUTLIVES its statement. protobuf's
// impl keeps `pointer{p: unsafe.Pointer(ms)}` from a method on *messageState and reads every field of the message
// through it: an offset added to it, then reflect.NewAt or a pointer cast. Go's pointer keeps the receiver alive and
// names it for as long as the pointer lives, across a collection, in a struct, a return and a call argument alike.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type pointer struct {
	p unsafe.Pointer
}

func (p pointer) Apply(offset uintptr) pointer {
	return pointer{p: unsafe.Add(p.p, offset)}
}

func (p pointer) AsValueOf(t reflect.Type) reflect.Value {
	return reflect.NewAt(t, p.p)
}

type message struct {
	name  string
	count int64
	tags  []string
}

// A store: the pointer lives in a struct after the method returns.
func (m *message) pointer() pointer {
	return pointer{p: unsafe.Pointer(m)}
}

// A return.
func (m *message) raw() unsafe.Pointer {
	return unsafe.Pointer(m)
}

func use(p unsafe.Pointer) *message {
	return (*message)(p)
}

// A call argument.
func (m *message) handed() *message {
	return use(unsafe.Pointer(m))
}

// A pointer parameter, which the converter also renders as the pointee.
func pointerOf(m *message) pointer {
	return pointer{p: unsafe.Pointer(m)}
}

func offsetOf(name string) uintptr {
	field, _ := reflect.TypeOf(message{}).FieldByName(name)
	return field.Offset
}

func main() {
	m := &message{name: "hello", count: 7, tags: []string{"a", "b"}}
	p := m.pointer()
	runtime.GC()

	fmt.Println("name", p.Apply(offsetOf("name")).AsValueOf(reflect.TypeOf("")).Elem().String())
	fmt.Println("count", *(*int64)(p.Apply(offsetOf("count")).p))

	*(*int64)(p.Apply(offsetOf("count")).p) = 9
	fmt.Println("write", m.count)

	tags := p.Apply(offsetOf("tags")).AsValueOf(reflect.TypeOf([]string(nil))).Elem()
	fmt.Println("tags", tags.Len(), tags.Index(1).String())

	q := (*message)(m.raw())
	runtime.GC()
	q.count++
	fmt.Println("return", m.count, q == m)

	fmt.Println("argument", m.handed() == m)

	r := pointerOf(m)
	runtime.GC()
	fmt.Println("param", (*message)(r.p).name, (*message)(r.p) == m)
}
