// Guards the map and allocation pulls that github.com/modern-go/reflect2 makes through //go:linkname
// (unsafe_link.go, go_above_118.go, go_above_19.go): reflect.mapiterinit, reflect.mapiternext,
// reflect.makemap, reflect.mapassign, reflect.mapaccess and reflect.unsafe_New, which json-iterator
// reaches for every map it encodes or decodes. Go's runtime pushes each body; the pulls must forward to
// managed bridges, not throwing stubs. The type word is reflect2's: the Data word of a reflect.Type
// interface. The iterator is reflect2's hiter: Go writes the current key and elem words into its first
// two fields, and reflect2's HasNext reads `key != nil`.
package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj interface{}) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func rtypeOf(t reflect.Type) unsafe.Pointer {
	return unpackEFace(t).data
}

// hiter is reflect2's copy of the runtime's iterator, the first two words ahead of the rest.
type hiter struct {
	key         unsafe.Pointer
	value       unsafe.Pointer
	t           unsafe.Pointer
	h           unsafe.Pointer
	buckets     unsafe.Pointer
	bptr        unsafe.Pointer
	overflow    *[]unsafe.Pointer
	oldoverflow *[]unsafe.Pointer
	startBucket uintptr
	offset      uint8
	wrapped     bool
	B           uint8
	i           uint8
	bucket      uintptr
	checkBucket uintptr
}

//go:linkname typedmemmove reflect.typedmemmove
func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

//go:linkname unsafe_New reflect.unsafe_New
func unsafe_New(rtype unsafe.Pointer) unsafe.Pointer

//go:linkname makemap reflect.makemap
func makemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)

//go:linkname mapassign reflect.mapassign
func mapassign(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer, val unsafe.Pointer)

//go:linkname mapaccess reflect.mapaccess
func mapaccess(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer) (val unsafe.Pointer)

//go:linkname mapiterinit reflect.mapiterinit
func mapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)

//go:linkname mapiternext reflect.mapiternext
func mapiternext(it *hiter)

// Labels is a named map type, the shape of a Kubernetes label set; holder carries it as a field, as the structs
// json-iterator encodes do.
type Labels map[string]int

type holder struct {
	N int64
	L Labels
}

var (
	tMap = rtypeOf(reflect.TypeOf(map[string]int(nil)))
	tKey = rtypeOf(reflect.TypeOf(""))
	tInt = rtypeOf(reflect.TypeOf(0))
)

// assign is reflect2's UnsafeSetIndex: a new key and a new elem (unsafe_New), filled, then mapassign over the word
// read from the map variable.
func assign(ptr unsafe.Pointer, k string, v int) { assignOf(tMap, ptr, k, v) }

func assignOf(rtype, ptr unsafe.Pointer, k string, v int) {
	key := unsafe_New(tKey)
	*(*string)(key) = k
	elem := unsafe_New(tInt)
	*(*int)(elem) = v
	mapassign(rtype, *(*unsafe.Pointer)(ptr), key, elem)
}

// entries is reflect2's UnsafeIterate over a map word: init, then read the two words and advance until key is nil.
func entries(m unsafe.Pointer) string { return entriesOf(tMap, m) }

func entriesOf(rtype, m unsafe.Pointer) string {
	it := new(hiter)
	mapiterinit(rtype, m, it)
	var got []string
	for it.key != nil {
		got = append(got, fmt.Sprintf("%s=%d", *(*string)(it.key), *(*int)(it.value)))
		mapiternext(it)
	}
	sort.Strings(got)
	return strings.Join(got, " ")
}

func main() {
	// json-iterator's map decode: UnsafeMakeMap returns &m for makemap's word, and UnsafeSet copies the map out of that
	// slot into the decoded variable (typedmemmove).
	var decoded map[string]int
	ptr := unsafe.Pointer(&decoded)
	made := makemap(tMap, 0)
	typedmemmove(tMap, ptr, unsafe.Pointer(&made))
	fmt.Println("1 made and stored:", decoded != nil, len(decoded))

	assign(ptr, "b", 2)
	assign(ptr, "a", 1)
	assign(ptr, "b", 3)
	fmt.Println("2 assigned through the variable's word:", len(decoded), decoded["a"], decoded["b"])

	// json-iterator's map encode: the Data word of an interface holding the map is the map's word.
	m := map[string]int{"x": 10, "y": 20, "z": 30}
	fmt.Println("3 iterate an interface's data word:", entries(unpackEFace(m).data))
	fmt.Println("4 iterate the variable's word:", entries(*(*unsafe.Pointer)(ptr)))

	key := unsafe_New(tKey)
	*(*string)(key) = "y"
	val := mapaccess(tMap, unpackEFace(m).data, key)
	fmt.Println("5 mapaccess present:", val != nil, *(*int)(val))
	*(*string)(key) = "w"
	fmt.Println("6 mapaccess absent:", mapaccess(tMap, unpackEFace(m).data, key) == nil)

	var nilMap map[string]int
	nilPtr := unsafe.Pointer(&nilMap)
	fmt.Println("7 nil map word:", *(*unsafe.Pointer)(nilPtr) == nil, "entries:", entries(*(*unsafe.Pointer)(nilPtr)) == "")
	fmt.Println("8 mapaccess on a nil map:", mapaccess(tMap, *(*unsafe.Pointer)(nilPtr), key) == nil)

	func() {
		defer func() {
			r := recover()
			fmt.Println("9 assign into a nil map panics:", strings.Contains(fmt.Sprint(r), "assignment to entry in nil map"))
		}()
		assign(nilPtr, "a", 1)
	}()

	n := unsafe_New(tInt)
	fmt.Println("10 unsafe_New is a zero value:", *(*int)(n))

	// json-iterator's map FIELD of a NAMED map type: reflect.New's pointer plus the field's offset is the field's
	// address, the map word is read through it, and the type word is the field type's.
	ht := reflect.TypeOf(holder{})
	hv := reflect.New(ht)
	hp := hv.Interface().(*holder)
	hp.L = Labels{"p": 7, "q": 8}
	lf, _ := ht.FieldByName("L")
	lptr := unsafe.Pointer(uintptr(hv.UnsafePointer()) + lf.Offset)
	tLabels := rtypeOf(lf.Type)
	fmt.Println("11 iterate a named map field's word:", entriesOf(tLabels, *(*unsafe.Pointer)(lptr)))
	assignOf(tLabels, lptr, "r", 9)
	fmt.Println("12 assign through a named map field's word:", len(hp.L), hp.L["r"])

	hp.L = nil
	madeL := makemap(tLabels, 0)
	typedmemmove(tLabels, lptr, unsafe.Pointer(&madeL))
	assignOf(tLabels, lptr, "s", 4)
	fmt.Println("13 made and stored into a nil named map field:", hp.L != nil, len(hp.L), hp.L["s"])
}
