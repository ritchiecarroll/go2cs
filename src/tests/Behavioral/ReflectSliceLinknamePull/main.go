// Guards what github.com/modern-go/reflect2, as published, needs to build slices and interfaces, which json-iterator
// reaches for every slice it decodes: the pulls of reflect.unsafe_NewArray and reflect.typedslicecopy (unsafe_link.go),
// whose bodies Go's runtime pushes, must forward to managed bridges, not throwing stubs; and packEFace writes an
// interface's header one word at a time, so each field store must reach the interface. A non-empty interface is read
// through its own header, whose first word points at an itab. The slice code is reflect2's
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

	// Elements that are arrays, which go2cs does not store one after another.
	var arrays [][2]byte
	ta := typeOfSlice(arrays)
	next := [2]byte{3, 4}
	for range 3 {
		ta.UnsafeAppend(unsafe.Pointer(&arrays), unsafe.Pointer(&next))
		next[0]++
	}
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

// both packs element i as reflect2's GetIndex and UnsafeIndirect do, under *T and then, after store, under T.
func (t *sliceType) both(s unsafe.Pointer, i int, sample interface{}, store func(p interface{})) (interface{}, interface{}) {
	at := t.UnsafeGetIndex(s, i)
	elem := reflect.TypeOf(sample).Elem()
	p := packEFace(rtypeOf(reflect.PointerTo(elem)), at)
	store(p)
	return p, packEFace(rtypeOf(elem), at)
}

type stamp struct {
	Wall uint64
	Loc  *int
}

type tags []string

func elements() {
	texts := []string{"a", "b", "c"}
	t := typeOfSlice(texts)
	p, v := t.both(unsafe.Pointer(&texts), 1, texts, func(p interface{}) { *p.(*string) = "B" })
	fmt.Println("string element:", texts, v, p.(*string) == &texts[1])

	ints := []int{1, 2, 3}
	ti := typeOfSlice(ints)
	_, v = ti.both(unsafe.Pointer(&ints), 2, ints, func(p interface{}) { *p.(*int) = 30 })
	fmt.Println("int element:", ints, v)

	names := []named{1, 2, 3}
	_, v = typeOfSlice(names).both(unsafe.Pointer(&names), 1, names, func(p interface{}) { *p.(*named) = 20 })
	fmt.Println("named element:", names, v)

	bytes := []byte{1, 2, 3}
	_, v = typeOfSlice(bytes).both(unsafe.Pointer(&bytes), 1, bytes, func(p interface{}) { *p.(*byte) = 20 })
	fmt.Println("byte element:", bytes, v)

	one := 1
	stamps := []stamp{{1, &one}, {2, nil}, {3, &one}}
	_, v = typeOfSlice(stamps).both(unsafe.Pointer(&stamps), 2, stamps, func(p interface{}) { p.(*stamp).Wall = 33 })
	fmt.Println("struct element:", stamps[0].Wall, stamps[2].Wall, v.(stamp).Wall, *v.(stamp).Loc)

	arrays := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	ta := typeOfSlice(arrays)
	_, v = ta.both(unsafe.Pointer(&arrays), 1, arrays, func(p interface{}) { p.(*[2]int)[0] = 30 })
	last := ta.UnsafeGetIndex(unsafe.Pointer(&arrays), 2)
	back := unsafe.Add(last, -2*int(ta.elemSize))
	within := unsafe.Add(unsafe.Pointer(&arrays[0]), ta.elemSize+unsafe.Sizeof(int(0)))
	fmt.Println("array element:", arrays, v, *(*[2]int)(last), *(*[2]int)(back), *(*int)(within))
	*(*int)(within) = 40
	fmt.Println("inside an array element:", arrays)

	// Inside a stepped element, as json-iterator reads a [][2]int: each step starts from the one before.
	fresh := [][2]int{{1, 2}, {3, 4}}
	second := ta.UnsafeGetIndex(unsafe.Pointer(&fresh), 1)
	fmt.Println("array element parts:", *(*int)(second), *(*int)(unsafe.Pointer(uintptr(second) + unsafe.Sizeof(int(0)))))

	words := [][2]string{{"a", "b"}, {"c", "d"}}
	_, v = typeOfSlice(words).both(unsafe.Pointer(&words), 1, words, func(p interface{}) { p.(*[2]string)[1] = "D" })
	fmt.Println("string array element:", words, v)

	grid := [2][2]int{{1, 2}, {3, 4}}
	row := unsafe.Add(unsafe.Pointer(&grid), unsafe.Sizeof(grid[0]))
	(*[2]int)(row)[1] = 44
	fmt.Println("array of arrays:", grid)

	// json-iterator reads the word of each element of a []*T and a []map[K]V, and stores one it made.
	pairs := []*pair{{"x", 1}, nil, {"z", 3}}
	tp := typeOfSlice(pairs)
	at := func(i int) *unsafe.Pointer { return (*unsafe.Pointer)(tp.UnsafeGetIndex(unsafe.Pointer(&pairs), i)) }
	fmt.Println("pointer words:", *at(0) == nil, *at(1) == nil, (*pair)(*at(2)).Name)
	*at(1) = unsafe.Pointer(&pair{"y", 2})
	fmt.Println("pointer stored:", *pairs[1], pairs[0].Name)
	maps := []map[string]int{{"a": 1}, nil, {"c": 3}}
	tm := typeOfSlice(maps)
	word := func(i int) unsafe.Pointer { return *(*unsafe.Pointer)(tm.UnsafeGetIndex(unsafe.Pointer(&maps), i)) }
	fmt.Println("map words:", word(0) == nil, word(1) == nil, word(2) == nil)

	// reflect.NewAt at the same places.
	reflect.NewAt(reflect.TypeOf(""), t.UnsafeGetIndex(unsafe.Pointer(&texts), 2)).Elem().SetString("C")
	reflect.NewAt(reflect.TypeOf(0), ti.UnsafeGetIndex(unsafe.Pointer(&ints), 1)).Elem().SetInt(22)
	fmt.Println("new at:", texts, ints)
}

func made() {
	// A defined slice type's header.
	list := tags{"a"}
	t := typeOfSlice([]string(nil))
	s := "b"
	t.UnsafeAppend(unsafe.Pointer(&list), unsafe.Pointer(&s))
	h := (*sliceHeader)(unsafe.Pointer(&list))
	fmt.Println("defined slice:", list, h.Len, h.Cap)
	h.Len = 1
	fmt.Println("defined slice shortened:", list, len(list))
	t.UnsafeSetNil(unsafe.Pointer(&list))
	fmt.Println("defined slice nil:", list == nil)
	fmt.Println("defined slice in an interface:", (*sliceHeader)(unpackEFace(tags{"x", "y"}).data).Len)

	// reflect2's MakeSlice: the address of a header struct under the slice's pointer type.
	packed := packEFace(rtypeOf(reflect.TypeOf((*[]string)(nil))), t.UnsafeMakeSlice(1, 3)).(*[]string)
	(*packed)[0] = "made"
	*packed = append(*packed, "more")
	fmt.Println("make slice:", *packed, len(*packed), cap(*packed))
	fmt.Println("make defined:", len(*packEFace(rtypeOf(reflect.TypeOf((*tags)(nil))), t.UnsafeMakeSlice(2, 2)).(*tags)))

	// The header of a slice variable, under that variable's pointer type, is the variable.
	texts := []string{"v"}
	same := packEFace(rtypeOf(reflect.TypeOf(&texts)), unsafe.Pointer((*sliceHeader)(unsafe.Pointer(&texts))))
	*same.(*[]string) = []string{"w"}
	fmt.Println("header of a variable:", texts)
}

// oneWord is a struct Go stores in an interface as the pointer it holds; one reads such a value as reflect2's callers do
// where its LikePtr answers true, at the address of the variable that keeps the Data word.
type oneWord struct{ P *pair }

func one() {
	target := &pair{"held", 4}
	for _, v := range []interface{}{oneWord{target}, [1]*pair{target}, struct{ O oneWord }{oneWord{target}}, oneWord{}} {
		data := unpackEFace(v).data
		word := load(unsafe.Pointer(&data))
		if word == nil {
			fmt.Println("one word: nil")
			continue
		}
		fmt.Println("one word:", *(*string)(word), *(*int)(unsafe.Pointer(uintptr(word) + unsafe.Offsetof(target.N))), packEFace(unpackEFace(v).rtype, word) == v)
	}
	held := map[string]int{"m": 1}
	data := unpackEFace(struct{ M map[string]int }{held}).data
	fmt.Println("one map:", load(unsafe.Pointer(&data)) == load(unsafe.Pointer(&held)))

	// A header built from parameters keeps what they point to.
	n := 7
	fmt.Println("from parameters:", *whole(rtypeOf(reflect.TypeOf(&n)), unsafe.Pointer(&n)).(*int))
}

func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

func whole(rtype, data unsafe.Pointer) interface{} {
	var i interface{}
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype, data}
	return i
}

type efacePointer *eface

type viewer struct{ *eface }

func storeThrough(pp **eface, data unsafe.Pointer) { (*pp).data = data }

// inlineViews stores an interface's data word through each other spelling of the pointer to its header.
func inlineViews() {
	x, y := 41, 42
	want := unsafe.Pointer(&y)
	read := func(v interface{}) int { return *v.(*int) }

	var inline interface{} = &x
	(*eface)(unsafe.Pointer(&inline)).data = want

	var value interface{} = 41
	(*eface)(unsafe.Pointer(&value)).data = want

	var defined interface{} = &x
	p := efacePointer(unsafe.Pointer(&defined))
	p.data = want

	var through interface{} = &x
	e := (*eface)(unsafe.Pointer(&through))
	storeThrough(&e, want)

	var embedded interface{} = &x
	w := viewer{(*eface)(unsafe.Pointer(&embedded))}
	w.data = want

	var whole, from interface{} = &x, &y
	w = viewer{(*eface)(unsafe.Pointer(&whole))}
	*w.eface = *(*eface)(unsafe.Pointer(&from))

	fmt.Println("views:", read(inline), value, read(defined), read(through), read(embedded), read(whole))

	// Each word through a view of its own: the first names no value beside the old one.
	var typeFirst, dataFirst interface{} = "s", nil
	(*eface)(unsafe.Pointer(&typeFirst)).rtype = rtypeOf(reflect.TypeOf(&y))
	(*eface)(unsafe.Pointer(&typeFirst)).data = want
	(*eface)(unsafe.Pointer(&dataFirst)).data = want
	(*eface)(unsafe.Pointer(&dataFirst)).rtype = rtypeOf(reflect.TypeOf(&y))
	fmt.Println("one word a view:", read(typeFirst), read(dataFirst))

	// Both words in one statement, through two views: each view is read before either word is stored.
	text := "t"
	var pair, swapped, fresh interface{} = 41, &text, nil
	r := rtypeOf(reflect.TypeOf(&y))
	(*eface)(unsafe.Pointer(&pair)).rtype, (*eface)(unsafe.Pointer(&pair)).data = r, want
	(*eface)(unsafe.Pointer(&swapped)).data, (*eface)(unsafe.Pointer(&swapped)).rtype = want, r
	(*eface)(unsafe.Pointer(&fresh)).rtype, (*eface)(unsafe.Pointer(&fresh)).data = r, want
	fmt.Println("one statement:", read(pair), read(swapped), read(fresh))

	// A pointer that a call finds is found once, in Go's order among the statement's other calls.
	found := 0
	next := func() int { found++; return found - 1 }
	var first, second interface{} = &x, &x
	headers := []*eface{(*eface)(unsafe.Pointer(&first)), (*eface)(unsafe.Pointer(&second))}
	headers[next()].data, headers[next()].data = want, want
	places := make([]int, 6)
	places[next()], headers[next()-3].data, places[next()] = next(), unsafe.Pointer(&x), next()
	fmt.Println("found once:", read(first), read(second), found, places)

	// The interface itself, assigned after its header's field, keeps that value; another interface takes nothing away.
	var itself, beside, other interface{} = 7, &x, nil
	e = (*eface)(unsafe.Pointer(&itself))
	e.rtype, itself = nil, text
	e = (*eface)(unsafe.Pointer(&beside))
	e.data, other = want, text
	fmt.Println("beside an interface:", itself, read(beside), other)

	// The same through a header struct with no name.
	var word, both, all interface{} = &x, 41, 41
	(*struct{ typ, data unsafe.Pointer })(unsafe.Pointer(&word)).data = want
	view := (*struct{ typ, data unsafe.Pointer })(unsafe.Pointer(&both))
	view.typ = r
	view.data = want
	*(*struct{ typ, data unsafe.Pointer })(unsafe.Pointer(&all)) = struct{ typ, data unsafe.Pointer }{r, want}
	fmt.Println("no name:", read(word), read(both), read(all))
}

// iface and itab are reflect2's: a non-empty interface's first word points at an itab, which holds the type.
type iface struct {
	itab *itab
	data unsafe.Pointer
}

type itab struct {
	ignore unsafe.Pointer
	rtype  unsafe.Pointer
}

// ifaceToEFace is reflect2's IFaceToEFace, word for word.
func ifaceToEFace(ptr unsafe.Pointer) interface{} {
	iface := (*iface)(ptr)
	if iface.itab == nil {
		return nil
	}
	return packEFace(iface.itab.rtype, iface.data)
}

type holder struct {
	n   int
	err error
	str fmt.Stringer
	any interface{}
}

// faces reads and writes a non-empty interface through its own header, as reflect2 does for a struct field of one.
func faces() {
	var none, err error
	err = fmt.Errorf("e1")
	fmt.Println("iface:", ifaceToEFace(unsafe.Pointer(&none)) == nil, ifaceToEFace(unsafe.Pointer(&err)))

	h := holder{1, err, named(5), "a"}
	p := unsafe.Pointer(&h)
	str := (*iface)(unsafe.Pointer(uintptr(p) + unsafe.Offsetof(h.str)))
	fmt.Println("fields:", ifaceToEFace(unsafe.Pointer(uintptr(p)+unsafe.Offsetof(h.err))), ifaceToEFace(unsafe.Pointer(str)), str.itab.rtype == rtypeOf(reflect.TypeOf(named(0))))

	(*eface)(unsafe.Pointer(uintptr(p) + unsafe.Offsetof(h.any))).data = unpackEFace("b").data
	fmt.Println("stored:", h.any)

	var other fmt.Stringer = named(6)
	fmt.Println("itab:", (*iface)(unsafe.Pointer(&other)).itab == str.itab, (*iface)(unsafe.Pointer(&h.str)) == str)

	// reflect2's assertType makes a reflect.Type of a type word by storing the data word of another.
	t := reflect.TypeOf(0)
	(*iface)(unsafe.Pointer(&t)).data = rtypeOf(reflect.TypeOf(h))
	fmt.Println("type:", t)
}

func main() {
	inlineViews()
	faces()
	slices()
	interfaces()
	raws()
	elements()
	made()
	one()
}
