// AtlasNamedRefusals pins the unsafe shapes that three libraries in the atlas top 25 reach and that go2cs refuses
// by name (KnownIssues, "go-toml/v2, json-iterator and reflect2 stop with a named refusal"), each reproduced
// without the module:
//
//   - go-toml/v2's unstable.(*Node).Child steps from one element of a []Node to another with uintptr arithmetic
//     (internal/danger.Stride), so every Unmarshal of a key/value stops;
//   - json-iterator encodes an `int` field with its int64 codec: it reads the field through a *int64, at the byte
//     offset reflect2 computed, from the data word of the interface holding the value. Over a struct that holds a
//     reference, that read stops; the same read through a *int, and an int64 field read through a *int64, are
//     served, and are kept here as the boundary;
//   - reflect2's UnsafeStructField.Set calls reflect.typedmemmove through //go:linkname, whose body Go's runtime
//     pushes and go2cs does not. The declaration converts to a stub (warning GO2CS2012) that throws a .NET
//     NotImplementedException when called, which recover does not catch, so the call would end this program: the
//     declaration is kept, and the golden pins the stub, but it is not called.
//
// Each line prints "ok" when the value is Go's or when the operation stops with its own named refusal. A silent
// wrong value prints WRONG, and any other panic prints its own text, so a refusal that turns into a wrong answer,
// or into a different failure, changes the output.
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

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

// add is reflect2's add, through which UnsafeStructField.UnsafeGet moves to a field.
func add(p unsafe.Pointer, x uintptr, whySafe string) unsafe.Pointer {
	return unsafe.Pointer(uintptr(p) + x)
}

//go:linkname typedmemmove reflect.typedmemmove
func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

func pin(label, refusal string, f func() (got, want any)) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.Contains(s, refusal) {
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

func main() {
	const noAddrArith = "unsafe pointer arithmetic on a managed pointer with no address"
	const noAddrDeref = "dereference of a managed pointer with no address"

	ns := []node{{kind: 1, child: 2}, {kind: 2, data: []byte("x")}, {kind: 3}}
	pin("go-toml stride to a later slice element", noAddrArith, func() (any, any) {
		n := &ns[0]
		c := (*node)(stride(unsafe.Pointer(n), unsafe.Sizeof(node{}), n.child))
		return c.kind, 3
	})

	var v any = rec{ID: 41, Tags: []string{"a"}, N: 7}
	t := reflect.TypeOf(rec{})
	idOff, nOff := t.Field(0).Offset, t.Field(2).Offset
	data := func() unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).data }

	pin("json-iterator int field read through *int64", noAddrDeref, func() (any, any) {
		return *(*int64)(add(data(), idOff, "same as non-reflect &v.field")), int64(41)
	})
	pin("boundary: the same int field read through *int", noAddrDeref, func() (any, any) {
		return *(*int)(add(data(), idOff, "same as non-reflect &v.field")), 41
	})
	pin("boundary: an int64 field read through *int64", noAddrDeref, func() (any, any) {
		return *(*int64)(add(data(), nOff, "same as non-reflect &v.field")), int64(7)
	})
}
