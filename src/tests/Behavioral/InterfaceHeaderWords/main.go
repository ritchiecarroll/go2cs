package main

// An interface's (Type, Data) header read and written through unsafe, as protobuf's protoreflect and reflect2 do it,
// and protobuf's first-field upcast to a defined type (impl's MessageStateOf). The Type word of a value is the
// descriptor reflect hands out for its type, so unpackEFace(x).rtype is unpackEFace(reflect.TypeOf(x)).data.

import (
	"fmt"
	"reflect"
	"unsafe"
)

// reflect2's eface, written whole (its go2cs fork's packEFace).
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

// protoreflect's ifaceHeader, with its zero-size alignment blank.
type ifaceHeader struct {
	_    [0]any
	Type unsafe.Pointer
	Data unsafe.Pointer
}

func typeOf(t any) unsafe.Pointer {
	return (*ifaceHeader)(unsafe.Pointer(&t)).Type
}

type value struct {
	typ unsafe.Pointer
	ptr unsafe.Pointer
}

func valueOfIface(v any) value {
	p := (*ifaceHeader)(unsafe.Pointer(&v))
	return value{typ: p.Type, ptr: p.Data}
}

func (v value) getIface() (x any) {
	*(*ifaceHeader)(unsafe.Pointer(&x)) = ifaceHeader{Type: v.typ, Data: v.ptr}
	return x
}

type point struct{ X, Y int }

// impl's message state: a generated message's first field, and a defined type over it.
type info struct{ name string }

type MessageState struct {
	atomicMessageInfo *info
}

type messageState MessageState

type message struct {
	state     MessageState
	sizeCache int32
	name      string
}

func messageStateOf(m *message) *messageState {
	return (*messageState)(unsafe.Pointer(m))
}

func (ms *messageState) message() *message {
	return (*message)(unsafe.Pointer(ms))
}

func main() {
	p := &point{1, 2}
	m := map[string]int{"a": 1}

	for _, x := range []any{int32(1), "s", point{3, 4}, p, m, nil} {
		agree := unpackEFace(x).rtype == unpackEFace(reflect.TypeOf(x)).data
		fmt.Printf("%T reflect agrees %v\n", x, agree)
	}

	fmt.Println("typeOf same type", typeOf(int32(1)) == typeOf(int32(2)))
	fmt.Println("typeOf other type", typeOf(int32(1)) == typeOf(int64(1)))
	fmt.Println("typeOf pointer vs value", typeOf(p) == typeOf(point{}))
	fmt.Println("typeOf nil", typeOf(nil) == nil)

	fmt.Println("round trip int32", valueOfIface(int32(7)).getIface() == any(int32(7)))
	fmt.Println("round trip string", valueOfIface("str").getIface() == any("str"))
	fmt.Println("round trip struct", valueOfIface(point{5, 6}).getIface() == any(point{5, 6}))
	fmt.Println("round trip pointer", valueOfIface(p).getIface() == any(p))
	fmt.Println("round trip map", valueOfIface(m).getIface().(map[string]int)["a"])
	fmt.Println("round trip nil", valueOfIface(nil).getIface() == nil)

	packed := packEFace(unpackEFace(p).rtype, unsafe.Pointer(p))
	fmt.Println("pack pointer", packed == any(p), packed.(*point).Y)

	mm := &message{name: "m"}
	ms := messageStateOf(mm)
	ms.atomicMessageInfo = &info{"mi"}
	fmt.Println("message state", mm.state.atomicMessageInfo.name, ms.message() == mm, ms.message().name)
}
