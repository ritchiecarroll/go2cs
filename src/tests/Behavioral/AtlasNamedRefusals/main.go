// AtlasNamedRefusals pins the unsafe shapes that three libraries in the atlas top 25 reach and that go2cs refuses
// by name (KnownIssues, "go-toml/v2, json-iterator and reflect2 stop with a named refusal"), each reproduced
// without the module:
//
//   - go-toml/v2's unstable.(*Node).Child steps from one element of a []Node to another with uintptr arithmetic
//     (internal/danger.Stride), so every Unmarshal of a key/value stops;
//   - json-iterator reads each struct field at the byte offset reflect2 computed, from the data word of the
//     interface holding the value. Over a struct that holds a reference, these reads stop: an int field read through
//     its int64 codec's *int64; a field of a defined integer type (MyInt) read through *int64; a pointer field read
//     through *unsafe.Pointer. A slice is read through reflect2's sliceHeader view of the interface's data word, which
//     stops too. The same int field read through a *int, an int64 field read through a *int64 and a MyInt field read
//     through a *MyInt are served, and are kept here as the boundary: those lines accept only Go's value;
//   - reflect2's UnsafeStructField.Set calls reflect.typedmemmove, and its map support calls reflect.makemap and
//     reflect.mapiterinit, all through //go:linkname, whose bodies Go's runtime pushes and go2cs does not. Each
//     declaration converts to a stub (warning GO2CS2012) that throws a .NET NotImplementedException when called,
//     which recover does not catch, so a call would end this program: the declarations are kept, and the golden pins
//     the stubs, but they are not called.
//
// Each refusal line prints "ok" when the value is Go's or when the operation stops with its own named refusal. A
// silent wrong value prints WRONG, and any other panic prints its own text, so a refusal that turns into a wrong
// answer, or into a different failure, changes the output.
package main

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// node has go-toml's Node shape: a struct that holds a reference, stored in a slice.
type node struct {
	kind  int
	data  []byte
	next  int
	child int
}

// stride is go-toml's internal/danger.Stride.
func stride(ptr unsafe.Pointer, size uintptr, offset int) unsafe.Pointer {
	return unsafe.Pointer(uintptr(ptr) + uintptr(int(size)*offset))
}

// rec has the shape of batch 6's json-iterator case: an int field first, then a field that holds a reference.
type rec struct {
	ID   int
	Tags []string
	N    int64
}

// MyInt is a defined integer type; json-iterator encodes it with its int64 codec.
type MyInt int64

type recDefined struct {
	V    MyInt
	Tags []string
}

type recPointer struct {
	P    *int
	Tags []string
}

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

// sliceHeader is reflect2's view of a slice.
type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

// add is reflect2's add, through which UnsafeStructField.UnsafeGet moves to a field and arrayAt to an element.
func add(p unsafe.Pointer, x uintptr, whySafe string) unsafe.Pointer {
	return unsafe.Pointer(uintptr(p) + x)
}

type hiter struct {
	key  unsafe.Pointer
	elem unsafe.Pointer
}

//go:linkname typedmemmove reflect.typedmemmove
func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

//go:linkname makemap reflect.makemap
func makemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)

//go:linkname mapiterinit reflect.mapiterinit
func mapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)

// pin prints "ok" for Go's value, or, when refusal is not empty, for a panic that names it.
func pin(label, refusal string, f func() (got, want any)) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if refusal != "" && strings.Contains(s, refusal) {
				fmt.Printf("%-52s ok\n", label)
				return
			}
			fmt.Printf("%-52s %s\n", label, s)
		}
	}()
	got, want := f()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		fmt.Printf("%-52s WRONG: got %v, want %v\n", label, got, want)
		return
	}
	fmt.Printf("%-52s ok\n", label)
}

// served pins a read go2cs serves: only Go's value prints ok, and any panic prints its text.
func served(label string, f func() (got, want any)) { pin(label, "", f) }

func dataOf(p *any) unsafe.Pointer { return (*eface)(unsafe.Pointer(p)).data }

func main() {
	const noAddrArith = "unsafe pointer arithmetic on a managed pointer with no address"
	const noAddrDeref = "dereference of a managed pointer with no address"
	const pointerWord = "unsafe.Pointer word: the slot is a native box over Go storage"
	const notGoLayout = "cannot read native memory as main.sliceHeader"

	ns := []node{{kind: 1, child: 2}, {kind: 2, data: []byte("x")}, {kind: 3}}
	pin("go-toml stride to a later slice element", noAddrArith, func() (any, any) {
		n := &ns[0]
		c := (*node)(stride(unsafe.Pointer(n), unsafe.Sizeof(node{}), n.child))
		return c.kind, 3
	})

	var v any = rec{ID: 41, Tags: []string{"a"}, N: 7}
	t := reflect.TypeOf(rec{})
	idOff, nOff := t.Field(0).Offset, t.Field(2).Offset

	pin("json-iterator int field read through *int64", noAddrDeref, func() (any, any) {
		return *(*int64)(add(dataOf(&v), idOff, "same as non-reflect &v.field")), int64(41)
	})
	served("boundary: the same int field read through *int", func() (any, any) {
		return *(*int)(add(dataOf(&v), idOff, "same as non-reflect &v.field")), 41
	})
	served("boundary: an int64 field read through *int64", func() (any, any) {
		return *(*int64)(add(dataOf(&v), nOff, "same as non-reflect &v.field")), int64(7)
	})

	var vd any = recDefined{V: 9, Tags: []string{"a"}}
	pin("json-iterator MyInt field read through *int64", noAddrDeref, func() (any, any) {
		return *(*int64)(add(dataOf(&vd), 0, "same as non-reflect &v.field")), int64(9)
	})
	served("boundary: the MyInt field read through *MyInt", func() (any, any) {
		return *(*MyInt)(add(dataOf(&vd), 0, "same as non-reflect &v.field")), MyInt(9)
	})

	five := 5
	var vp any = recPointer{P: &five, Tags: []string{"a"}}
	pOff := reflect.TypeOf(recPointer{}).Field(0).Offset
	pin("json-iterator pointer field read as unsafe.Pointer", pointerWord, func() (any, any) {
		return *(*int)(*(*unsafe.Pointer)(add(dataOf(&vp), pOff, "same as non-reflect &v.field"))), 5
	})

	var vs any = []int{1, 2, 3}
	pin("json-iterator slice element through sliceHeader", notGoLayout, func() (any, any) {
		h := (*sliceHeader)(dataOf(&vs))
		return *(*int)(add(h.Data, 1*unsafe.Sizeof(int(0)), "i < len")), 2
	})
}
