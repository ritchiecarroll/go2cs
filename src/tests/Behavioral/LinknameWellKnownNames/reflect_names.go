package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	kind, data unsafe.Pointer
}

func typ(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).kind }

func word(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).data }

var reflectNames = []test{
	{"reflect.addReflectOff", testReflectAddReflectOff},
	{"reflect.add", testReflectAdd},
	{"reflect.toType", testReflectToType},
	{"reflect.mapassign", testReflectMapassign},
	{"reflect.mapassign0", testReflectMapassign0},
	{"reflect.ifaceE2I", testReflectIfaceE2I},
	{"reflect.makemap", testReflectMakemap},
	{"reflect.maplen", testReflectMaplen},
	{"reflect.mapaccess", testReflectMapaccess},
	{"reflect.mapiterinit", testReflectMapiterinit},
	{"reflect.mapiternext", testReflectMapiternext},
	{"reflect.mapiterkey", testReflectMapiterkey},
	{"reflect.mapiterelem", testReflectMapiterelem},
	{"reflect.unsafe_New", testReflectUnsafeNew},
	{"reflect.unsafe_NewArray", testReflectUnsafeNewArray},
	{"reflect.typedmemmove", testReflectTypedmemmove},
	{"reflect.typedslicecopy", testReflectTypedslicecopy},
	{"reflect.typedmemclr", testReflectTypedmemclr},
	{"reflect.typelinks", testReflectTypelinks},
	{"reflect.resolveNameOff", testReflectResolveNameOff},
	{"reflect.resolveTypeOff", testReflectResolveTypeOff},
	{"reflect.resolveTextOff", testReflectResolveTextOff},
	{"runtime.mapiterinit", testRuntimeMapiterinit},
	{"runtime.mapiternext", testRuntimeMapiternext},
	{"runtime.makemap", testRuntimeMakemap},
	{"runtime.mapaccess2", testRuntimeMapaccess2},
	{"runtime.mapdelete", testRuntimeMapdelete},
	{"runtime.mapaccess2_fast32", testRuntimeMapaccess2Fast32},
	{"runtime.mapaccess2_fast64", testRuntimeMapaccess2Fast64},
	{"runtime.mapaccess2_faststr", testRuntimeMapaccess2Faststr},
}

//go:linkname reflectAddReflectOff reflect.addReflectOff
func reflectAddReflectOff(ptr unsafe.Pointer) int32

func testReflectAddReflectOff() {
	x := 1
	fmt.Println(reflectAddReflectOff(unsafe.Pointer(&x)) < 0)
}

//go:linkname reflectAdd reflect.add
func reflectAdd(p unsafe.Pointer, x uintptr, whySafe string) unsafe.Pointer

func testReflectAdd() {
	a := [2]int32{1, 2}
	fmt.Println(*(*int32)(reflectAdd(unsafe.Pointer(&a[0]), 4, "x")))
}

//go:linkname reflectToType reflect.toType
func reflectToType(t unsafe.Pointer) reflect.Type

func testReflectToType() {
	fmt.Println(reflectToType(typ(int32(1))))
}

//go:linkname reflectMapassign reflect.mapassign
func reflectMapassign(rtype unsafe.Pointer, m unsafe.Pointer, key, val unsafe.Pointer)

func testReflectMapassign() {
	m := map[string]int{}
	k, v := "a", 5
	reflectMapassign(typ(m), word(m), unsafe.Pointer(&k), unsafe.Pointer(&v))
	fmt.Println(m)
}

//go:linkname reflectMapassign0 reflect.mapassign0
func reflectMapassign0(rtype unsafe.Pointer, m unsafe.Pointer, key, val unsafe.Pointer)

func testReflectMapassign0() {
	m := map[string]int{}
	k, v := "a", 5
	reflectMapassign0(typ(m), word(m), unsafe.Pointer(&k), unsafe.Pointer(&v))
	fmt.Println(m)
}

type st int

func (s st) String() string { return "st" }

//go:linkname reflectIfaceE2I reflect.ifaceE2I
func reflectIfaceE2I(rtype unsafe.Pointer, src interface{}, dst unsafe.Pointer)

func testReflectIfaceE2I() {
	var d fmt.Stringer
	t := reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	reflectIfaceE2I(word2Re2i(&t), st(1), unsafe.Pointer(&d))
	fmt.Println(d)
}

func word2Re2i(t *reflect.Type) unsafe.Pointer { return (*eface)(unsafe.Pointer(t)).data }

//go:linkname reflectMakemap reflect.makemap
func reflectMakemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)

func testReflectMakemap() {
	p := reflectMakemap(typ(map[string]int{}), 4)
	m := *(*map[string]int)(unsafe.Pointer(&p))
	m["a"] = 1
	fmt.Println(m)
}

//go:linkname reflectMaplen reflect.maplen
func reflectMaplen(m unsafe.Pointer) int

func testReflectMaplen() {
	fmt.Println(reflectMaplen(word(map[string]int{"a": 1, "b": 2})), reflectMaplen(nil))
}

//go:linkname reflectMapaccess reflect.mapaccess
func reflectMapaccess(rtype, m, key unsafe.Pointer) (val unsafe.Pointer)

func testReflectMapaccess() {
	m := map[string]int{"a": 7}
	k := "a"
	fmt.Println(*(*int)(reflectMapaccess(typ(m), word(m), unsafe.Pointer(&k))))
	k = "z"
	fmt.Println(reflectMapaccess(typ(m), word(m), unsafe.Pointer(&k)) == nil)
}

type hiter struct {
	key, value unsafe.Pointer
	rest       [10]unsafe.Pointer
}

//go:linkname reflectMapiterinit reflect.mapiterinit
func reflectMapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)

func testReflectMapiterinit() {
	m := map[string]int{"a": 7}
	var it hiter
	reflectMapiterinit(typ(m), word(m), &it)
	fmt.Println(*(*string)(it.key), *(*int)(it.value))
}

//go:linkname reflectMapiternext reflect.mapiternext
func reflectMapiternext(it *hiter)

func testReflectMapiternext() {
	m := map[string]int{"a": 7, "b": 8}
	var it hiter
	n := 0
	for reflectMapiterinit(typ(m), word(m), &it); it.key != nil; reflectMapiternext(&it) {
		n += *(*int)(it.value)
	}
	fmt.Println(n)
}

//go:linkname reflectMapiterkey reflect.mapiterkey
func reflectMapiterkey(it *hiter) unsafe.Pointer

func testReflectMapiterkey() {
	m := map[string]int{"a": 7}
	var it hiter
	reflectMapiterinit(typ(m), word(m), &it)
	fmt.Println(*(*string)(reflectMapiterkey(&it)))
}

//go:linkname reflectMapiterelem reflect.mapiterelem
func reflectMapiterelem(it *hiter) unsafe.Pointer

func testReflectMapiterelem() {
	m := map[string]int{"a": 7}
	var it hiter
	reflectMapiterinit(typ(m), word(m), &it)
	fmt.Println(*(*int)(reflectMapiterelem(&it)))
}

//go:linkname reflectUnsafeNew reflect.unsafe_New
func reflectUnsafeNew(rtype unsafe.Pointer) unsafe.Pointer

func testReflectUnsafeNew() {
	p := (*int)(reflectUnsafeNew(typ(1)))
	*p += 3
	fmt.Println(*p)
}

//go:linkname reflectUnsafeNewArray reflect.unsafe_NewArray
func reflectUnsafeNewArray(rtype unsafe.Pointer, length int) unsafe.Pointer

func testReflectUnsafeNewArray() {
	p := reflectUnsafeNewArray(typ(1), 3)
	s := unsafe.Slice((*int)(p), 3)
	s[2] = 4
	fmt.Println(s)
}

//go:linkname reflectTypedmemmove reflect.typedmemmove
func reflectTypedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

func testReflectTypedmemmove() {
	a, b := "x", "y"
	reflectTypedmemmove(typ(a), unsafe.Pointer(&a), unsafe.Pointer(&b))
	fmt.Println(a, b)
}

type sliceHeader struct {
	Data     unsafe.Pointer
	Len, Cap int
}

//go:linkname reflectTypedslicecopy reflect.typedslicecopy
func reflectTypedslicecopy(elemType unsafe.Pointer, dst, src sliceHeader) int

func testReflectTypedslicecopy() {
	a, b := make([]string, 2), []string{"x", "y", "z"}
	n := reflectTypedslicecopy(typ(""), *(*sliceHeader)(unsafe.Pointer(&a)), *(*sliceHeader)(unsafe.Pointer(&b)))
	fmt.Println(n, a)
}

//go:linkname reflectTypedmemclr reflect.typedmemclr
func reflectTypedmemclr(typ unsafe.Pointer, dst unsafe.Pointer)

func testReflectTypedmemclr() {
	a := "x"
	reflectTypedmemclr(typ(a), unsafe.Pointer(&a))
	fmt.Printf("%q\n", a)
}

//go:linkname reflectTypelinks reflect.typelinks
func reflectTypelinks() (sections []unsafe.Pointer, offset [][]int32)

func testReflectTypelinks() {
	a, b := reflectTypelinks()
	fmt.Println(len(a) == len(b))
}

//go:linkname reflectResolveNameOff reflect.resolveNameOff
func reflectResolveNameOff(ptrInModule unsafe.Pointer, off int32) unsafe.Pointer

func testReflectResolveNameOff() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		reflectResolveNameOff(nil, 0)
	}
}

//go:linkname reflectResolveTypeOff reflect.resolveTypeOff
func reflectResolveTypeOff(rtype unsafe.Pointer, off int32) unsafe.Pointer

func testReflectResolveTypeOff() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		reflectResolveTypeOff(nil, 0)
	}
}

//go:linkname reflectResolveTextOff reflect.resolveTextOff
func reflectResolveTextOff(rtype unsafe.Pointer, off int32) unsafe.Pointer

func testReflectResolveTextOff() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		reflectResolveTextOff(nil, 0)
	}
}

//go:linkname runtimeMapiterinit runtime.mapiterinit
func runtimeMapiterinit(t unsafe.Pointer, m unsafe.Pointer, it *hiter)

func testRuntimeMapiterinit() {
	m := map[string]int{"a": 7}
	var it hiter
	runtimeMapiterinit(typ(m), word(m), &it)
	fmt.Println(*(*string)(it.key), *(*int)(it.value))
}

//go:linkname runtimeMapiternext runtime.mapiternext
func runtimeMapiternext(it *hiter)

func testRuntimeMapiternext() {
	m := map[string]int{"a": 7, "b": 8}
	var it hiter
	n := 0
	for runtimeMapiterinit(typ(m), word(m), &it); it.key != nil; runtimeMapiternext(&it) {
		n += *(*int)(it.value)
	}
	fmt.Println(n)
}

//go:linkname runtimeMakemap runtime.makemap
func runtimeMakemap(typ unsafe.Pointer, size int, h unsafe.Pointer) unsafe.Pointer

func testRuntimeMakemap() {
	p := runtimeMakemap(typ(map[string]int{}), 4, nil)
	m := *(*map[string]int)(unsafe.Pointer(&p))
	m["a"] = 1
	fmt.Println(m)
}

//go:linkname runtimeMapaccess2 runtime.mapaccess2
func runtimeMapaccess2(typ, m, key unsafe.Pointer) (val unsafe.Pointer, ok bool)

func testRuntimeMapaccess2() {
	m := map[string]int{"a": 7}
	k := "a"
	v, ok := runtimeMapaccess2(typ(m), word(m), unsafe.Pointer(&k))
	fmt.Println(*(*int)(v), ok)
	k = "z"
	v, ok = runtimeMapaccess2(typ(m), word(m), unsafe.Pointer(&k))
	fmt.Println(ok)
}

//go:linkname runtimeMapdelete runtime.mapdelete
func runtimeMapdelete(t, m, k unsafe.Pointer)

func testRuntimeMapdelete() {
	m := map[string]int{"a": 1, "b": 2}
	k := "a"
	runtimeMapdelete(typ(m), word(m), unsafe.Pointer(&k))
	fmt.Println(m)
}

//go:linkname runtimeMapaccess2Fast32 runtime.mapaccess2_fast32
func runtimeMapaccess2Fast32(typ, m unsafe.Pointer, key uint32) (val unsafe.Pointer, ok bool)

func testRuntimeMapaccess2Fast32() {
	m := map[uint32]int{3: 7}
	v, ok := runtimeMapaccess2Fast32(typ(m), word(m), 3)
	fmt.Println(*(*int)(v), ok)
}

//go:linkname runtimeMapaccess2Fast64 runtime.mapaccess2_fast64
func runtimeMapaccess2Fast64(typ, m unsafe.Pointer, key uint64) (val unsafe.Pointer, ok bool)

func testRuntimeMapaccess2Fast64() {
	m := map[uint64]int{3: 7}
	v, ok := runtimeMapaccess2Fast64(typ(m), word(m), 3)
	fmt.Println(*(*int)(v), ok)
}

//go:linkname runtimeMapaccess2Faststr runtime.mapaccess2_faststr
func runtimeMapaccess2Faststr(typ, m unsafe.Pointer, key string) (val unsafe.Pointer, ok bool)

func testRuntimeMapaccess2Faststr() {
	m := map[string]int{"a": 7}
	v, ok := runtimeMapaccess2Faststr(typ(m), word(m), "a")
	fmt.Println(*(*int)(v), ok)
}
