// Changed by the go2cs authors in 2026 for the go2cs project, under the Apache License 2.0 (LICENSE):
// interface type and data words are modeled through package reflect. See FORK.md.

package reflect2

import (
	"reflect"
	"sync"
	"unsafe"
)

// go2cs fork: an interface value's two words are not readable through unsafe.Pointer when the program is
// converted to C#, so this file models them through package reflect instead.
//
// The type word is a pointer to a tag allocated once per reflect.Type and kept in a registry, so two values of
// one dynamic type answer the same word, as Go's *rtype does, and the word maps back to its reflect.Type.
//
// The data word is the pointer itself for a pointer type, as in Go. For every other type it is a pointer to a
// fresh variable holding a copy of the value. That is the only shape the rest of this fork produces and reads,
// and LikePtr is true only for pointer types to match it.

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

type rtypeTag struct {
	t reflect.Type
}

var rtypes sync.Map // reflect.Type -> *rtypeTag

func rtypeOf(t reflect.Type) unsafe.Pointer {
	if t == nil {
		return nil
	}
	if tag, ok := rtypes.Load(t); ok {
		return unsafe.Pointer(tag.(*rtypeTag))
	}
	tag, _ := rtypes.LoadOrStore(t, &rtypeTag{t: t})
	return unsafe.Pointer(tag.(*rtypeTag))
}

func typeOfRType(rtype unsafe.Pointer) reflect.Type {
	if rtype == nil {
		return nil
	}
	return (*rtypeTag)(rtype).t
}

func dataOf(obj interface{}) unsafe.Pointer {
	if obj == nil {
		return nil
	}
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		return addrOf(v.Elem())
	}
	return newVar(v.Type(), v)
}

// dataIsNil answers Go's `data == nil` for an interface value: nil, or a nil value of a pointer-shaped kind.
func dataIsNil(obj interface{}) bool {
	if obj == nil {
		return true
	}
	v := reflect.ValueOf(obj)
	switch v.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return v.IsNil()
	}
	return false
}

func unpackEFace(obj interface{}) *eface {
	if obj == nil {
		return &eface{}
	}
	return &eface{rtype: rtypeOf(reflect.TypeOf(obj)), data: dataOf(obj)}
}

func packEFace(rtype unsafe.Pointer, data unsafe.Pointer) interface{} {
	t := typeOfRType(rtype)
	if t == nil {
		return nil
	}
	if t.Kind() == reflect.Ptr {
		if data == nil {
			return reflect.Zero(t).Interface()
		}
		return valueAt(t.Elem(), data).Addr().Interface()
	}
	return valueAt(t, data).Interface()
}

// addrOf answers a pointer to the addressable variable v.
func addrOf(v reflect.Value) unsafe.Pointer {
	return v.Addr().UnsafePointer()
}

// valueAt is the variable of type t that ptr points to.
func valueAt(t reflect.Type, ptr unsafe.Pointer) reflect.Value {
	return reflect.NewAt(t, ptr).Elem()
}

// newVar allocates a variable of type t holding v and answers a pointer to it.
func newVar(t reflect.Type, v reflect.Value) unsafe.Pointer {
	p := reflect.New(t)
	p.Elem().Set(v)
	return addrOf(p.Elem())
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
	assertType("Type.IsNil argument 1", type2.ptrRType, objEFace.rtype)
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
	assertType("Type.Indirect argument 1", type2.ptrRType, objEFace.rtype)
	return type2.UnsafeIndirect(objEFace.data)
}

func (type2 *UnsafeEFaceType) UnsafeIndirect(ptr unsafe.Pointer) interface{} {
	return *(*interface{})(ptr)
}

func reflectZero(t reflect.Type) reflect.Value {
	return reflect.Zero(t)
}
