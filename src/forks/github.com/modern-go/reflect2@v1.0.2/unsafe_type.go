// Changed by the go2cs authors in 2026 for the go2cs project, under the Apache License 2.0 (LICENSE):
// type words are named back through unsafe_eface.go, and assertType reads the actual type from the value. See FORK.md.

package reflect2

import (
	"reflect"
	"unsafe"
)

type unsafeType struct {
	safeType
	rtype    unsafe.Pointer
	ptrRType unsafe.Pointer
}

func newUnsafeType(cfg *frozenConfig, type1 reflect.Type) *unsafeType {
	return &unsafeType{
		safeType: safeType{
			Type: type1,
			cfg:  cfg,
		},
		rtype:    rtypeOf(type1),
		ptrRType: rtypeOf(reflect.PtrTo(type1)),
	}
}

func (type2 *unsafeType) Set(obj interface{}, val interface{}) {
	objEFace := unpackEFace(obj)
	assertType("Type.Set argument 1", type2.ptrRType, objEFace)
	valEFace := unpackEFace(val)
	assertType("Type.Set argument 2", type2.ptrRType, valEFace)
	type2.UnsafeSet(objEFace.data, valEFace.data)
}

func (type2 *unsafeType) UnsafeSet(ptr unsafe.Pointer, val unsafe.Pointer) {
	typedmemmove(type2.rtype, ptr, val)
}

func (type2 *unsafeType) IsNil(obj interface{}) bool {
	objEFace := unpackEFace(obj)
	assertType("Type.IsNil argument 1", type2.ptrRType, objEFace)
	return type2.UnsafeIsNil(objEFace.data)
}

func (type2 *unsafeType) UnsafeIsNil(ptr unsafe.Pointer) bool {
	return ptr == nil
}

func (type2 *unsafeType) UnsafeNew() unsafe.Pointer {
	return unsafe_New(type2.rtype)
}

func (type2 *unsafeType) New() interface{} {
	return packEFace(type2.ptrRType, type2.UnsafeNew())
}

func (type2 *unsafeType) PackEFace(ptr unsafe.Pointer) interface{} {
	return packEFace(type2.ptrRType, ptr)
}

func (type2 *unsafeType) RType() uintptr {
	return uintptr(type2.rtype)
}

func (type2 *unsafeType) Indirect(obj interface{}) interface{} {
	objEFace := unpackEFace(obj)
	assertType("Type.Indirect argument 1", type2.ptrRType, objEFace)
	return type2.UnsafeIndirect(objEFace.data)
}

func (type2 *unsafeType) UnsafeIndirect(obj unsafe.Pointer) interface{} {
	return packEFace(type2.rtype, obj)
}

func (type2 *unsafeType) LikePtr() bool {
	return false
}

// go2cs fork: the actual argument is its interface's two words, so the panic names its type from the value itself.
func assertType(where string, expectRType unsafe.Pointer, actual *eface) {
	if expectRType != actual.rtype {
		panic(where + ": expect " + typeOfRType(expectRType).String() + ", actual " + typeOfEFace(actual).String())
	}
}
