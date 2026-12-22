// Guards what github.com/modern-go/reflect2, as published, needs to build slices and interfaces, which json-iterator
// reaches for every slice it decodes: the pulls of reflect.unsafe_NewArray and reflect.typedslicecopy (unsafe_link.go),
// whose bodies Go's runtime pushes, must forward to managed bridges, not throwing stubs; and packEFace writes an
// interface's header one word at a time, so each field store must reach the interface. The slice code is reflect2's
// (unsafe_slice.go), over its own sliceHeader. The last part reads a field of one defined slice type as another, as
// json-iterator reads its RawMessage as encoding/json's.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

func unpackEFace(obj interface{}) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func rtypeOf(t reflect.Type) unsafe.Pointer {
	return unpackEFace(t).data
}

// packEFace is reflect2's, word for word.
func packEFace(rtype unsafe.Pointer, data unsafe.Pointer) interface{} {
	var i interface{}
	e := (*eface)(unsafe.Pointer(&i))
	e.rtype = rtype
	e.data = data
	return i
}

//go:linkname unsafe_New reflect.unsafe_New
func unsafe_New(rtype unsafe.Pointer) unsafe.Pointer

//go:linkname typedmemmove reflect.typedmemmove
func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

//go:linkname unsafe_NewArray reflect.unsafe_NewArray
func unsafe_NewArray(rtype unsafe.Pointer, length int) unsafe.Pointer

//go:linkname typedslicecopy reflect.typedslicecopy
func typedslicecopy(elemType unsafe.Pointer, dst, src sliceHeader) int

// sliceType is reflect2's UnsafeSliceType, with the methods json-iterator calls.
type sliceType struct {
	elemRType unsafe.Pointer
	elemSize  uintptr
}

func typeOfSlice(s interface{}) *sliceType {
	elem := reflect.TypeOf(s).Elem()
	return &sliceType{rtypeOf(elem), elem.Size()}
}

func (t *sliceType) UnsafeMakeSlice(length int, cap int) unsafe.Pointer {
	header := &sliceHeader{unsafe_NewArray(t.elemRType, cap), length, cap}
	return unsafe.Pointer(header)
}

func (t *sliceType) UnsafeSet(ptr unsafe.Pointer, val unsafe.Pointer) {
	*(*sliceHeader)(ptr) = *(*sliceHeader)(val)
}

func (t *sliceType) UnsafeSetNil(ptr unsafe.Pointer) {
	header := (*sliceHeader)(ptr)
	header.Len = 0
	header.Cap = 0
	header.Data = nil
}

func (t *sliceType) UnsafeGetIndex(obj unsafe.Pointer, index int) unsafe.Pointer {
	header := (*sliceHeader)(obj)
	return unsafe.Pointer(uintptr(header.Data) + uintptr(index)*t.elemSize)
}

func (t *sliceType) UnsafeGrow(obj unsafe.Pointer, newLength int) {
	header := (*sliceHeader)(obj)
	if newLength <= header.Cap {
		header.Len = newLength
		return
	}
	newCap := header.Cap
	if newCap == 0 {
		newCap = newLength
	}
	for newCap < newLength {
		newCap += newCap
	}
	newHeader := (*sliceHeader)(t.UnsafeMakeSlice(header.Len, newCap))
	typedslicecopy(t.elemRType, *newHeader, *header)
	header.Data = newHeader.Data
	header.Cap = newHeader.Cap
	header.Len = newLength
}

func (t *sliceType) UnsafeAppend(obj unsafe.Pointer, elem unsafe.Pointer) {
	oldLen := (*sliceHeader)(obj).Len
	t.UnsafeGrow(obj, oldLen+1)
	typedmemmove(t.elemRType, t.UnsafeGetIndex(obj, oldLen), elem)
}

type pair struct {
	Name string
	N    int
}

type record struct {
	ID    int
	Tags  []string
	Pairs []pair
	Raw   rawA
	End   int
}

// rawA and rawB are json-iterator's RawMessage and encoding/json's.
type rawA []byte
type rawB []byte

type named int

func (n named) String() string { return fmt.Sprintf("named(%d)", int(n)) }

func slices() {
	var ints []int
	t := typeOfSlice(ints)
	for i := 1; i <= 5; i++ {
		v := i * 10
		t.UnsafeAppend(unsafe.Pointer(&ints), unsafe.Pointer(&v))
	}
	fmt.Println("ints:", ints, len(ints), cap(ints))

	// The backing the old header named is untouched by the grown one.
	three := make([]int, 3, 3)
	three[0] = 7
	old := three
	t.UnsafeGrow(unsafe.Pointer(&three), 4)
	three[0] = 8
	fmt.Println("grown:", three, "old:", old)

	r := record{ID: 1, End: 9}
	ts := typeOfSlice(r.Tags)
	for _, s := range []string{"a", "bc", "def"} {
		ts.UnsafeAppend(unsafe.Pointer(&r.Tags), unsafe.Pointer(&s))
	}
	tp := typeOfSlice(r.Pairs)
	for i, s := range []string{"x", "y", "z"} {
		p := pair{s, i}
		tp.UnsafeAppend(unsafe.Pointer(&r.Pairs), unsafe.Pointer(&p))
	}
	fmt.Printf("record: %+v\n", r)

	// An empty array in JSON: a non-nil slice of no elements over a new backing of none.
	ts.UnsafeSet(unsafe.Pointer(&r.Tags), ts.UnsafeMakeSlice(0, 0))
	fmt.Println("empty:", r.Tags == nil, len(r.Tags), cap(r.Tags))
	tp.UnsafeSetNil(unsafe.Pointer(&r.Pairs))
	fmt.Println("nil:", r.Pairs == nil, r.ID, r.End)

	// The first element of a slice of arrays. go2cs refuses a step to a later one by name (Known issues).
	var arrays [][2]byte
	ta := typeOfSlice(arrays)
	next := [2]byte{3, 4}
	ta.UnsafeAppend(unsafe.Pointer(&arrays), unsafe.Pointer(&next))
	arrays[0][0] = 9
	fmt.Println("arrays:", arrays, next)

	pointers := []*pair(nil)
	tq := typeOfSlice(pointers)
	target := &pair{"p", 1}
	tq.UnsafeAppend(unsafe.Pointer(&pointers), unsafe.Pointer(&target))
	target.N = 2
	fmt.Println("pointers:", len(pointers), *pointers[0])

	a, b := []int{1, 2, 3}, []int{4, 5}
	n := typedslicecopy(t.elemRType, *(*sliceHeader)(unsafe.Pointer(&a)), *(*sliceHeader)(unsafe.Pointer(&b)))
	fmt.Println("copy:", n, a)
	n = typedslicecopy(t.elemRType, *(*sliceHeader)(unsafe.Pointer(&a)), sliceHeader{})
	fmt.Println("copy of none:", n, a)

	// reflect's own Copy and SliceAt, which the two pulls answer through: an overlap, and an array element type.
	words := []string{"a", "b", "c", "d"}
	fmt.Println("overlap:", reflect.Copy(reflect.ValueOf(words[1:]), reflect.ValueOf(words)), words)
	grid := [][2]byte{{1, 2}, {3, 4}}
	at := reflect.SliceAt(reflect.TypeOf(next), unsafe.Pointer(&grid[0]), 2)
	fmt.Println("slice at:", at.Type(), at.Interface())

	func() {
		defer func() { fmt.Println("negative:", recover()) }()
		unsafe_NewArray(t.elemRType, -1)
	}()
}

func interfaces() {
	n := 42
	p := packEFace(rtypeOf(reflect.TypeOf(&n)), unsafe.Pointer(&n))
	*p.(*int) = 43
	fmt.Println("pointer:", n)

	// reflect2's New: a pointer type's word beside a new value's address.
	made := packEFace(rtypeOf(reflect.TypeOf((*pair)(nil))), unsafe_New(rtypeOf(reflect.TypeOf(pair{}))))
	made.(*pair).Name = "new"
	fmt.Printf("new: %+v\n", made)

	// A value type: the header holds the Type alone until the Data store, and no value of it exists between the two.
	s := "text"
	fmt.Println("string:", packEFace(rtypeOf(reflect.TypeOf("")), unsafe.Pointer(&s)))
	v := named(5)
	fmt.Println("named:", packEFace(rtypeOf(reflect.TypeOf(v)), unsafe.Pointer(&v)))
	fmt.Println("nil pointer:", packEFace(rtypeOf(reflect.TypeOf(&n)), nil).(*int) == nil)

	// Data first, then Type.
	var i interface{}
	e := (*eface)(unsafe.Pointer(&i))
	e.data = unsafe.Pointer(&s)
	e.rtype = rtypeOf(reflect.TypeOf(""))
	fmt.Println("data first:", i)

	// Over an interface that already holds a value of another type.
	e.rtype = rtypeOf(reflect.TypeOf(v))
	e.data = unsafe.Pointer(&v)
	fmt.Println("replaced:", i)

	// Both words in one statement, and one word through a pointer that is no variable.
	e.rtype, e.data = rtypeOf(reflect.TypeOf("")), unsafe.Pointer(&s)
	fmt.Println("both:", i)
	other := "other"
	(*eface)(unsafe.Pointer(&i)).data = unsafe.Pointer(&other)
	fmt.Println("data alone:", i)
	setData(e, unsafe.Pointer(&s))
	fmt.Println("through a parameter:", i)

	// Whole, through a variable.
	*e = eface{rtypeOf(reflect.TypeOf(v)), unsafe.Pointer(&v)}
	fmt.Println("whole:", i)
	e.rtype = nil
	fmt.Println("nil:", i == nil)
}

func setData(e *eface, data unsafe.Pointer) {
	e.data = data
}

func raws() {
	r := record{Raw: rawA("raw"), End: 5}
	base := unsafe.Pointer(&r)
	field := unsafe.Pointer(uintptr(base) + unsafe.Offsetof(r.Raw))
	b := *(*rawB)(field)
	fmt.Println("raw:", string(b), len(b), cap(b) >= 3)
	*(*rawB)(field) = rawB("written")
	fmt.Println("raw store:", string(r.Raw), r.End)
}

func main() {
	slices()
	interfaces()
	raws()
}
