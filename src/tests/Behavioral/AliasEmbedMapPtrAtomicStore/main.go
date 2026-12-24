package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"

	"AliasEmbedMapPtrAtomicStore/lib"
)

// A struct embedding an interface through its alias: the field is ExtensionDescriptor, its type
// FieldDescriptor, and the promoted methods forward through the field (protobuf's extension.go).
type extensionTypeDescriptor struct {
	lib.ExtensionDescriptor
	kind string
}

func (x *extensionTypeDescriptor) Kind() string                        { return x.kind }
func (x *extensionTypeDescriptor) Descriptor() lib.ExtensionDescriptor { return x.ExtensionDescriptor }

func describe(d lib.ExtensionDescriptor) string {
	var t lib.ExtensionTypeDescriptor = &extensionTypeDescriptor{ExtensionDescriptor: d, kind: "ext"}
	var f lib.FieldDescriptor = t
	return fmt.Sprintf("%s %d %t %s %d", t.Name(), t.Number(), t.IsExtension(), t.Kind(), f.Number()+t.Descriptor().Number())
}

// The same embed two levels down: outerDesc promotes the alias-named field through innerDesc.
type innerDesc struct{ lib.ExtensionDescriptor }

type outerDesc struct{ innerDesc }

func describeDeep(d lib.ExtensionDescriptor) string {
	var f lib.FieldDescriptor = &outerDesc{innerDesc{d}}
	return fmt.Sprintf("%s %d %t", f.Name(), f.Number(), f.IsExtension())
}

// The same embed below a POINTER embed, held as a pointer and as a value (cel-go's mutableList{ *baseList }).
type pointerDesc struct {
	*innerDesc
	more int
}

type belowPointerDesc struct{ pointerDesc }

func describeThroughPointer(d lib.ExtensionDescriptor) string {
	p := &pointerDesc{&innerDesc{d}, 1}
	forms := [4]lib.FieldDescriptor{p, *p, belowPointerDesc{*p}, &belowPointerDesc{*p}}
	p.ExtensionDescriptor = lib.Field{N: d.Number() + 1, Text: "set"}
	s := ""
	for _, f := range forms {
		s += fmt.Sprint(f.Name(), f.Number(), " ")
	}
	return s
}

// A pointer to a map converted to a pointer to a defined map over it, and back (protobuf's
// message_reflect.go). Both pointers name the same variable, so a store through one is seen
// through the other.
type extensionField struct{ v int }

type extensionMap map[int32]extensionField

func (m *extensionMap) Len() int { return len(*m) }

func grow(p *map[int32]extensionField) int {
	n := (*extensionMap)(p).Len()
	*(*extensionMap)(p) = extensionMap{7: {v: 1}, 8: {v: 2}, 9: {v: 3}}
	return n*10 + len(*p)
}

func empty(m *extensionMap) int {
	*(*map[int32]extensionField)(m) = nil
	return len(*m)
}

// The unnamed map spelled through an alias: a pointer to the defined map converted to a pointer to the alias.
// A store through the converted pointer is seen through the original.
type plainMap = map[int32]extensionField

func viaAlias(m *extensionMap) int {
	q := (*plainMap)(m)
	*q = plainMap{2: {v: 3}, 4: {v: 5}}
	return len(*m)
}

// An atomic store of a pointer parameter into a pointer field (protobuf's pointer_unsafe.go).
type messageInfo struct{ name string }

type messageState struct{ atomicMessageInfo *messageInfo }

func (ms *messageState) load() *messageInfo {
	return (*messageInfo)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&ms.atomicMessageInfo))))
}

func (ms *messageState) store(mi *messageInfo) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ms.atomicMessageInfo)), unsafe.Pointer(mi))
}

// The same store with the pointer parenthesized, and from a pointer receiver.
func (ms *messageState) storeParen(mi *messageInfo) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ms.atomicMessageInfo)), unsafe.Pointer((mi)))
}

func (mi *messageInfo) publish(ms *messageState) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ms.atomicMessageInfo)), unsafe.Pointer(mi))
}

func main() {
	fmt.Println("embed:", describe(lib.Field{N: 4, Text: "fext"}))
	fmt.Println("through a pointer embed:", describeThroughPointer(lib.Field{N: 5, Text: "deep"}))
	fmt.Println("embed deep:", describeDeep(lib.Field{N: 6, Text: "deep"}))

	m := map[int32]extensionField{1: {v: 2}, 3: {v: 4}}
	fmt.Println("grow:", grow(&m), len(m), m[8].v)
	em := extensionMap{1: {v: 1}}
	fmt.Println("empty:", empty(&em), em == nil)
	am := extensionMap{1: {v: 1}}
	fmt.Println("alias:", viaAlias(&am), am[4].v)

	var ms messageState
	mi := &messageInfo{name: "mi"}
	ms.store(mi)
	fmt.Println("store:", ms.load().name, ms.load() == mi)
	mp := &messageInfo{name: "paren"}
	ms.storeParen(mp)
	fmt.Println("store paren:", ms.load().name, ms.load() == mp)
	pub := &messageInfo{name: "pub"}
	pub.publish(&ms)
	fmt.Println("publish:", ms.load().name, ms.load() == pub)
}
