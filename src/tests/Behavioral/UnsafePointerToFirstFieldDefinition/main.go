// UnsafePointerToFirstFieldDefinition: protobuf's MessageStateOf with the pointer held as an unsafe.Pointer VALUE.
// impl's `(*messageState)(unsafe.Pointer(p))` takes p, a protoimpl.Pointer, so the operand is not a typed pointer:
// the cast reaches the struct's first field, whose type is the target's by definition (`type messageState
// MessageState`), from a pointer to the whole message. Go reads the same bytes at offset 0; every write through
// either pointer is seen through the other, and LoadMessageInfo reads what the message's own field holds.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type MessageInfo struct {
	name string
}

type MessageState struct {
	atomicMessageInfo *MessageInfo
}

type messageState MessageState

func (ms *messageState) LoadMessageInfo() *MessageInfo {
	return (*MessageInfo)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&ms.atomicMessageInfo))))
}

func (ms *messageState) StoreMessageInfo(mi *MessageInfo) {
	// A plain store: the atomic store of a pointer has a converter wall of its own (protobuf W7).
	ms.atomicMessageInfo = mi
}

type Pointer unsafe.Pointer

func MessageStateOf(p Pointer) *messageState {
	return (*messageState)(unsafe.Pointer(p))
}

type StringValue struct {
	state MessageState
	Value string
	count int
}

// protobuf's generated ProtoReflect, as a function: `protoimpl.X.MessageStateOf(protoimpl.Pointer(x))`.
func protoReflect(x *StringValue) *messageState {
	ms := MessageStateOf(Pointer(x))

	if ms.LoadMessageInfo() == nil {
		ms.StoreMessageInfo(&MessageInfo{name: "StringValue"})
	}

	return ms
}

// A first field with no pointer in it: the view still aliases the parent's field.
type header struct {
	n   int32
	tag string
}

type view header

type record struct {
	h    header
	body []byte
}

func main() {
	x := &StringValue{Value: "hello"}
	ms := protoReflect(x)
	fmt.Println("load", ms.LoadMessageInfo().name, x.state.atomicMessageInfo.name)

	ms2 := protoReflect(x)
	fmt.Println("same", ms == ms2, ms2.LoadMessageInfo() == x.state.atomicMessageInfo)

	x.state.atomicMessageInfo = &MessageInfo{name: "replaced"}
	fmt.Println("parent write", ms.LoadMessageInfo().name)

	ms.StoreMessageInfo(&MessageInfo{name: "stored"})
	fmt.Println("view write", x.state.atomicMessageInfo.name, x.Value)

	r := &record{h: header{n: 7, tag: "t"}, body: []byte("b")}
	var p unsafe.Pointer = unsafe.Pointer(r)
	v := (*view)(p)
	v.n++
	v.tag = "u"
	fmt.Println("view", r.h.n, r.h.tag, v.n, v.tag, string(r.body))

	r.h.n = 40
	fmt.Println("parent", v.n)

	w := (*view)(unsafe.Pointer(r))
	fmt.Println("agree", w == v, w.n, w.tag)
}
