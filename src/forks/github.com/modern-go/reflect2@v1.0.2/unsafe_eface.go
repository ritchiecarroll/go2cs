// Changed by the go2cs authors in 2026 for the go2cs project, under the Apache License 2.0 (LICENSE):
// the interface header is written whole, pointers are taken from interface data words, and type words are named
// back to their reflect.Type. See FORK.md.

package reflect2

import (
	"reflect"
	"sync"
	"unsafe"
)

// go2cs fork: an interface value's two words are read as the original reads them, through (*eface)(unsafe.Pointer(&i)).
// Under Go that is the runtime's own header. A program converted by go2cs serves the same view from golib's interface
// header (docs/KnownIssues.md, "An interface's Type and Data words through unsafe have four limits"): the type word is
// the dynamic type's canonical descriptor, the one reflect.TypeOf hands out, and the data word of a pointer or an
// unsafe.Pointer is the pointer. The data word of every other dynamic type points to a fresh copy of the value, including
// a map, chan, func or one-pointer array or struct, whose Go data word is the value itself; the word of a nil one is nil,
// as in Go. directWords tells the two apart, and LikePtr follows it.
//
// Three things here differ from the original, each because golib's header asks for it, and each is the original's
// behavior under Go:
//
//   - packEFace writes the header whole. A field store through a reinterpreted local is not committed under go2cs.
//   - addrOf and newVar take a pointer from the data word of an interface holding it. golib's header refuses a data word
//     that reflect.Value.UnsafePointer answers, and accepts the pointer an interface holds.
//   - typeOfRType names a type word back through a map filled where this package takes the word from a reflect.Type.
//     golib's header refuses to pack a type word as a reflect.Type's data word.

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj interface{}) *eface {
	e := (*eface)(unsafe.Pointer(&obj))
	if directWords || e.data != nil || e.rtype == nil {
		return e
	}
	// Under go2cs a caller reads THROUGH the data word of a map, chan, func or one-pointer value (LikePtr is false), and
	// the word of a nil one is nil, as in Go. It gets a variable holding that nil instead. The word of a pointer or an
	// unsafe.Pointer is the value itself, nil or not.
	t := reflect.TypeOf(obj)
	if k := t.Kind(); k == reflect.Ptr || k == reflect.UnsafePointer {
		return e
	}
	return &eface{rtype: e.rtype, data: addrOf(reflect.New(t).Elem())}
}

func packEFace(rtype unsafe.Pointer, data unsafe.Pointer) interface{} {
	var i interface{}
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

// directWords is true when the data word of a [1]*int is the pointer it holds, as in Go. Under go2cs the data word of
// every value that is not a pointer or an unsafe.Pointer points to a copy, so it is false there.
var directWords = dataWordOf([1]*int{&probe}) == unsafe.Pointer(&probe)

var probe int

func dataWordOf(obj interface{}) unsafe.Pointer {
	return (*eface)(unsafe.Pointer(&obj)).data
}

// typesByRType names each type word rtypeOf answers back to its reflect.Type. It mints no word. INTERIM: it retires
// when golib's interface header accepts a type word as a reflect.Type's data word (the eface pointer-family seat's
// row C), so that typeOfRType can be packEFace(rtypeOf(rtypeType), rtype).(reflect.Type) as under Go.
var typesByRType sync.Map // unsafe.Pointer -> reflect.Type

// rtypeOf is the type word of t, the original's unpackEFace(t).data.
func rtypeOf(t reflect.Type) unsafe.Pointer {
	if t == nil {
		return nil
	}
	rtype := unpackEFace(t).data
	typesByRType.LoadOrStore(rtype, t)
	return rtype
}

// typeOfRType is the reflect.Type of a type word rtypeOf answered.
func typeOfRType(rtype unsafe.Pointer) reflect.Type {
	if t, ok := typesByRType.Load(rtype); ok {
		return t.(reflect.Type)
	}
	return nil
}

// typeOfEFace is the dynamic type of the interface the two words name.
func typeOfEFace(e *eface) reflect.Type {
	return reflect.TypeOf(packEFace(e.rtype, e.data))
}

// likePtr is LikePtr for t: the original's likePtrType where an interface's data word holds such a value itself, and
// only a pointer where it points to a copy.
func likePtr(t reflect.Type) bool {
	if t.Kind() == reflect.Ptr {
		return true
	}
	return directWords && likePtrType(t)
}

// dataIsNil answers whether obj's data word is nil, the original's unpackEFace(obj).data == nil. It reads the word itself:
// under go2cs unpackEFace gives a nil map, chan, func or one-pointer value a variable to read through.
func dataIsNil(obj interface{}) bool {
	return dataWordOf(obj) == nil
}

// addrOf answers a pointer to the addressable variable v. A variable reached through an unexported field cannot hand
// out its address as an interface, so reflect.NewAt re-types the same address first.
func addrOf(v reflect.Value) unsafe.Pointer {
	p := v.Addr()
	if !p.CanInterface() {
		p = reflect.NewAt(v.Type(), p.UnsafePointer())
	}
	return unpackEFace(p.Interface()).data
}

// valueAt is the variable of type t that ptr points to.
func valueAt(t reflect.Type, ptr unsafe.Pointer) reflect.Value {
	return reflect.NewAt(t, ptr).Elem()
}

// newVar allocates a variable of type t holding v and answers a pointer to it.
func newVar(t reflect.Type, v reflect.Value) unsafe.Pointer {
	p := reflect.New(t)
	p.Elem().Set(v)
	return unpackEFace(p.Interface()).data
}

type UnsafeEFaceType struct {
	unsafeType
}

func newUnsafeEFaceType(cfg *frozenConfig, type1 reflect.Type) *UnsafeEFaceType {
	return &UnsafeEFaceType{
		unsafeType: *newUnsafeType(cfg, type1),
	}
}

func (type2 *UnsafeEFaceType) IsNil(obj interface{}) bool {
	if obj == nil {
		return true
	}
	objEFace := unpackEFace(obj)
	assertType("Type.IsNil argument 1", type2.ptrRType, objEFace)
	return type2.UnsafeIsNil(objEFace.data)
}

func (type2 *UnsafeEFaceType) UnsafeIsNil(ptr unsafe.Pointer) bool {
	if ptr == nil {
		return true
	}
	return dataIsNil(*(*interface{})(ptr))
}

func (type2 *UnsafeEFaceType) Indirect(obj interface{}) interface{} {
	objEFace := unpackEFace(obj)
	assertType("Type.Indirect argument 1", type2.ptrRType, objEFace)
	return type2.UnsafeIndirect(objEFace.data)
}

func (type2 *UnsafeEFaceType) UnsafeIndirect(ptr unsafe.Pointer) interface{} {
	return *(*interface{})(ptr)
}

func reflectZero(t reflect.Type) reflect.Value {
	return reflect.Zero(t)
}
