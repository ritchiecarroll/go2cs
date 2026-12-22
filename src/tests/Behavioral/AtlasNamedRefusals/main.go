// AtlasNamedRefusals pins the unsafe shapes that three libraries in the atlas top 25 reach, each reproduced
// without the module (KnownIssues, "go-toml/v2, json-iterator and reflect2 stop with a named refusal"). Some are
// served and some go2cs still refuses by name:
//
//   - go-toml/v2's unstable.(*Node).Child steps from one element of a []Node to another with uintptr arithmetic
//     (internal/danger.Stride). Served: the step reaches the later element;
//   - json-iterator reads each struct field at the byte offset reflect2 computed, from the data word of the
//     interface holding the value. Over a struct that holds a reference, an int field read through its int64
//     codec's *int64 and a field of a defined integer type (MyInt) read through *int64 are served, as are the same
//     int field read through a *int, an int64 field read through a *int64 and a MyInt field read through a *MyInt.
//     A slice read through reflect2's sliceHeader view of the interface's data word is served, and so is a slice
//     field read through the view of the field's address, at offset 0 or not, with a header store through it.
//     A pointer field read through *unsafe.Pointer is served, from the interface's data word and at its offset in a
//     struct reflect.New made, and so are the nil test of a map field, of a named map field and of a named channel
//     field, and a pointer embed read the same way. Two still stop by name: a store through the view of an
//     interface's data word (the word holds a copy of the slice, so the store could not reach the interface), and the
//     view of the interface variable itself, which Go reads as the interface's two words. Beside the field word view,
//     three near misses stop by name: a string field and a slice field each read as *unsafe.Pointer, and a store of a
//     pointer the field cannot hold. A map field's word, of a map or a named map type, still stops when it is held in
//     a variable and read back through reflect.NewAt (with the converted reflect's nil dereference) and when a word
//     loaded from another map variable is stored at the field. json-iterator does neither: it hands the word to the
//     map pulls, which ReflectMapLinknamePull runs over a named map field;
//   - reflect2's UnsafeStructField.Set calls reflect.typedmemmove, and its map support calls reflect.makemap and
//     reflect.mapiterinit, all through //go:linkname, whose bodies Go's runtime pushes. All three are forwarded to
//     bridges in reflect, and the golden pins the forwards; ReflectMapLinknamePull runs the map pulls. The three
//     declarations are kept here, and none is called.
//
// A served line prints "ok" only for Go's value. A refusal line prints "ok" when the value is Go's or when the
// operation stops with its own named refusal. A silent wrong value prints WRONG, and any other panic prints its own
// text, so a served read that starts to refuse, a refusal that turns into a wrong answer, or a different failure
// changes the output.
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

// recFields holds every pointer-shaped field kind json-iterator reads as *unsafe.Pointer at the field's offset, and
// the shapes beside them: a named map type, a named channel type, a string, a slice and a pointer embed.
type recFields struct {
	N int64
	P *int
	M map[string]int
	L Labels
	C Feed
	S string
	B []int
	*Inner
}

// Labels is a named map type, the shape of a Kubernetes label set.
type Labels map[string]int

// Feed is a named channel type.
type Feed chan int

type Inner struct{ X int }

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

// pair holds a slice at a non-zero offset, and pairFirst one at offset 0: reflect2's UnsafeSliceType reads a slice
// field through the sliceHeader view of the field's address.
type pair struct {
	a int
	b []int
}

type pairFirst struct {
	b []int
	a int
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
	ns := []node{{kind: 1, child: 2}, {kind: 2, data: []byte("x")}, {kind: 3}}
	served("go-toml stride to a later slice element", func() (any, any) {
		n := &ns[0]
		c := (*node)(stride(unsafe.Pointer(n), unsafe.Sizeof(node{}), n.child))
		return c.kind, 3
	})

	var v any = rec{ID: 41, Tags: []string{"a"}, N: 7}
	t := reflect.TypeOf(rec{})
	idOff, nOff := t.Field(0).Offset, t.Field(2).Offset

	served("json-iterator int field read through *int64", func() (any, any) {
		return *(*int64)(add(dataOf(&v), idOff, "same as non-reflect &v.field")), int64(41)
	})
	served("boundary: the same int field read through *int", func() (any, any) {
		return *(*int)(add(dataOf(&v), idOff, "same as non-reflect &v.field")), 41
	})
	served("boundary: an int64 field read through *int64", func() (any, any) {
		return *(*int64)(add(dataOf(&v), nOff, "same as non-reflect &v.field")), int64(7)
	})

	var vd any = recDefined{V: 9, Tags: []string{"a"}}
	served("json-iterator MyInt field read through *int64", func() (any, any) {
		return *(*int64)(add(dataOf(&vd), 0, "same as non-reflect &v.field")), int64(9)
	})
	served("boundary: the MyInt field read through *MyInt", func() (any, any) {
		return *(*MyInt)(add(dataOf(&vd), 0, "same as non-reflect &v.field")), MyInt(9)
	})

	five := 5
	var vp any = recPointer{P: &five, Tags: []string{"a"}}
	pOff := reflect.TypeOf(recPointer{}).Field(0).Offset
	served("json-iterator pointer field read as unsafe.Pointer", func() (any, any) {
		return *(*int)(*(*unsafe.Pointer)(add(dataOf(&vp), pOff, "same as non-reflect &v.field"))), 5
	})

	// The field word view at a field offset (P5 step 2): reflect.New's pointer plus the field's offset, as
	// json-iterator's OptionalEncoder, OptionalDecoder and map encoders reach it.
	const arithmetic = "unsafe pointer arithmetic on a managed pointer with no address"
	const variableStore = "unsafe.Pointer store: the stored pointer names no live Go object"
	const nilDeref = "invalid memory address or nil pointer dereference"
	rt := reflect.TypeOf(recFields{})
	rv := reflect.New(rt)
	rp := rv.Interface().(*recFields)
	six := 6
	rp.P, rp.M, rp.L, rp.C, rp.S, rp.B, rp.Inner = &six, map[string]int{"k": 1}, Labels{"a": 1}, make(Feed), "str", []int{1, 2}, &Inner{X: 3}
	fieldWord := func(name string) *unsafe.Pointer {
		f, _ := rt.FieldByName(name)
		return (*unsafe.Pointer)(add(rv.UnsafePointer(), f.Offset, "same as non-reflect &v.field"))
	}
	served("json-iterator pointer field read at its offset", func() (any, any) {
		return *(*int)(*fieldWord("P")), 6
	})
	served("json-iterator map field nil test at its offset", func() (any, any) {
		return *fieldWord("M") != nil, true
	})
	served("named map field nil test at its offset", func() (any, any) {
		return *fieldWord("L") != nil, true
	})
	// A loaded map word held in a variable and read back as the map, and a map word loaded from another variable and
	// stored at the field: both stop for an unnamed map field too, so a named one is pinned beside it.
	pin("map word read back through reflect.NewAt", nilDeref, func() (any, any) {
		w, mf := *fieldWord("M"), rt.Field(2)
		return fmt.Sprint(mf.Type, reflect.NewAt(mf.Type, unsafe.Pointer(&w)).Elem().Len()), "map[string]int 1"
	})
	pin("named map word read back through reflect.NewAt", nilDeref, func() (any, any) {
		w, lf := *fieldWord("L"), rt.Field(3)
		return fmt.Sprint(lf.Type, reflect.NewAt(lf.Type, unsafe.Pointer(&w)).Elem().Len()), "main.Labels 1"
	})
	pin("map word stored from another variable", variableStore, func() (any, any) {
		other := map[string]int{"b": 2, "c": 3}
		*fieldWord("M") = *(*unsafe.Pointer)(unsafe.Pointer(&other))
		return fmt.Sprint(len(rp.M), rp.M["b"]), "2 2"
	})
	pin("named map word stored from another variable", variableStore, func() (any, any) {
		other := Labels{"b": 2, "c": 3}
		*fieldWord("L") = *(*unsafe.Pointer)(unsafe.Pointer(&other))
		return fmt.Sprint(len(rp.L), rp.L["b"]), "2 2"
	})
	served("named channel field nil test at its offset", func() (any, any) {
		return *fieldWord("C") != nil, true
	})
	pin("string field read as unsafe.Pointer", arithmetic, func() (any, any) {
		return *fieldWord("S") == unsafe.Pointer(unsafe.StringData(rp.S)), true
	})
	pin("slice field read as unsafe.Pointer", arithmetic, func() (any, any) {
		return *fieldWord("B") == unsafe.Pointer(unsafe.SliceData(rp.B)), true
	})
	served("pointer embed read as unsafe.Pointer", func() (any, any) {
		return *fieldWord("Inner") == unsafe.Pointer(rp.Inner), true
	})
	pin("store of a pointer the field cannot hold", variableStore, func() (any, any) {
		k := int64(7)
		*fieldWord("P") = unsafe.Pointer(&k)
		return unsafe.Pointer(rp.P) == unsafe.Pointer(&k), true
	})

	var vs any = []int{1, 2, 3}
	served("json-iterator slice element through sliceHeader", func() (any, any) {
		h := (*sliceHeader)(dataOf(&vs))
		return *(*int)(add(h.Data, 1*unsafe.Sizeof(int(0)), "i < len")), 2
	})

	var vw any = []int{1, 2, 3}
	pin("store through sliceHeader of an interface data word", "the view is read only", func() (any, any) {
		h := (*sliceHeader)(dataOf(&vw))
		h.Len = 1
		return len(vw.([]int)), 1
	})

	pin("sliceHeader over the interface variable itself", "dereference of a managed pointer with no address (*main.sliceHeader", func() (any, any) {
		h := (*sliceHeader)(unsafe.Pointer(&vw))
		return h.Data == (*eface)(unsafe.Pointer(&vw)).rtype, true
	})

	q := &pair{a: 1, b: []int{7, 8, 9}}
	bOff := unsafe.Offsetof(q.b)
	served("reflect2 slice field read at a non-zero offset", func() (any, any) {
		h := (*sliceHeader)(add(unsafe.Pointer(q), bOff, "same as non-reflect &v.field"))
		return fmt.Sprint(h.Len, h.Cap, *(*int)(h.Data)), "3 3 7"
	})
	served("reflect2 slice field header store", func() (any, any) {
		h := (*sliceHeader)(add(unsafe.Pointer(q), bOff, "same as non-reflect &v.field"))
		h.Len = 2
		return fmt.Sprint(len(q.b), cap(q.b), q.b), "2 3 [7 8]"
	})

	served("slice field through unsafe.Add and Offsetof", func() (any, any) {
		h := (*sliceHeader)(unsafe.Add(unsafe.Pointer(q), unsafe.Offsetof(q.b)))
		return fmt.Sprint(h.Len, h.Cap, *(*int)(add(h.Data, 1*unsafe.Sizeof(int(0)), "i < len"))), "2 3 8"
	})

	q0 := &pairFirst{b: []int{4, 5}, a: 6}
	served("reflect2 slice field read at offset 0", func() (any, any) {
		h := (*sliceHeader)(add(unsafe.Pointer(q0), 0, "same as non-reflect &v.field"))
		return fmt.Sprint(h.Len, h.Cap, *(*int)(h.Data)), "2 2 4"
	})
}
