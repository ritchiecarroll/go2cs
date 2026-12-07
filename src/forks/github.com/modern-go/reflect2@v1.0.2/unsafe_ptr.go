// Changed by the go2cs authors in 2026 for the go2cs project, under the Apache License 2.0 (LICENSE):
// nil tests and indirection read through package reflect, and LikePtr is true only for pointers. See FORK.md.

package reflect2

import (
	"reflect"
	"unsafe"
)

type UnsafePtrType struct {
	unsafeType
}

func newUnsafePtrType(cfg *frozenConfig, type1 reflect.Type) *UnsafePtrType {
	return &UnsafePtrType{
		unsafeType: *newUnsafeType(cfg, type1),
	}
}

func (type2 *UnsafePtrType) IsNil(obj interface{}) bool {
	if obj == nil {
		return true
	}
	objEFace := unpackEFace(obj)
	assertType("Type.IsNil argument 1", type2.ptrRType, objEFace.rtype)
	return type2.UnsafeIsNil(objEFace.data)
}

func (type2 *UnsafePtrType) UnsafeIsNil(ptr unsafe.Pointer) bool {
	if ptr == nil {
		return true
	}
	return valueAt(type2.Type, ptr).IsNil()
}

func (type2 *UnsafePtrType) LikePtr() bool {
	return type2.Type.Kind() == reflect.Ptr // go2cs fork: chan and func data words point to a copy
}

func (type2 *UnsafePtrType) Indirect(obj interface{}) interface{} {
	objEFace := unpackEFace(obj)
	assertType("Type.Indirect argument 1", type2.ptrRType, objEFace.rtype)
	return type2.UnsafeIndirect(objEFace.data)
}

func (type2 *UnsafePtrType) UnsafeIndirect(ptr unsafe.Pointer) interface{} {
	if type2.Kind() == reflect.Ptr {
		// go2cs fork: read one pointer word, as the original does. json-iterator's referenceDecoder passes the
		// address of its own unsafe.Pointer parameter here, a variable that is not of this pointer type, so
		// reflect.NewAt over it would not read the word under go2cs.
		return packEFace(type2.rtype, *(*unsafe.Pointer)(ptr))
	}
	// A chan or func variable: its data word in this fork points to a copy (unsafe_eface.go), so read the variable.
	return valueAt(type2.Type, ptr).Interface()
}
