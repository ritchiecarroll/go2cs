package main

// An interface's (Type, Data) header read and written through unsafe, as protobuf's protoreflect and reflect2 do it,
// and protobuf's first-field upcast to a defined type (impl's MessageStateOf). The Type word of a value is the
// descriptor reflect hands out for its type, so unpackEFace(x).rtype is unpackEFace(reflect.TypeOf(x)).data.

import (
	"fmt"
	"math"
	"reflect"
	"unsafe"
)

// reflect2's eface, written whole (its go2cs fork's packEFace).
type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj any) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func packEFace(rtype, data unsafe.Pointer) (i any) {
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

// protoreflect's ifaceHeader, with its zero-size alignment blank.
type ifaceHeader struct {
	_    [0]any
	Type unsafe.Pointer
	Data unsafe.Pointer
}

func typeOf(t any) unsafe.Pointer {
	return (*ifaceHeader)(unsafe.Pointer(&t)).Type
}

type value struct {
	typ unsafe.Pointer
	ptr unsafe.Pointer
}

func valueOfIface(v any) value {
	p := (*ifaceHeader)(unsafe.Pointer(&v))
	return value{typ: p.Type, ptr: p.Data}
}

func (v value) getIface() (x any) {
	*(*ifaceHeader)(unsafe.Pointer(&x)) = ifaceHeader{Type: v.typ, Data: v.ptr}
	return x
}

type point struct{ X, Y int }

// impl's message state: a generated message's first field, and a defined type over it.
type info struct{ name string }

type MessageState struct {
	atomicMessageInfo *info
}

type messageState MessageState

type message struct {
	state     MessageState
	sizeCache int32
	name      string
}

func messageStateOf(m *message) *messageState {
	return (*messageState)(unsafe.Pointer(m))
}

func (ms *messageState) message() *message {
	return (*message)(unsafe.Pointer(ms))
}

// gopher-lua's number pool: the header of one interface variable stays a pointer, and storing its Data word alone makes the
// variable hold the float64 at that address under the number type its Type word names.
type stringer interface{ String() string }

type number float64

func (n number) String() string { return fmt.Sprint("number ", float64(n)) }

type itabHeader struct {
	itab unsafe.Pointer
	word unsafe.Pointer
}

type pool struct {
	page     []float64
	scratch  stringer
	scratchP *itabHeader
}

func (p *pool) box(n number) stringer {
	if cap(p.page) == len(p.page) {
		p.page = make([]float64, 0, 2)
	}

	p.page = append(p.page, float64(n))
	p.scratchP.word = unsafe.Pointer(&p.page[len(p.page)-1])
	return p.scratch
}

type (
	small int32
	name  string
	list  []int
	open  bool
)

// swapped stores the address data alone beside v's own Type word.
func swapped(v any, data unsafe.Pointer) any {
	(*eface)(unsafe.Pointer(&v)).data = data
	return v
}

func sameKinds() {
	p := &pool{scratch: number(0)}
	p.scratchP = (*itabHeader)(unsafe.Pointer(&p.scratch))
	a, b, c := p.box(2584), p.box(-1), p.box(3.25)
	fmt.Println("pool", a, b, c, a == stringer(number(2584)), b.(number)+1)

	n, s, l, t := int32(-7), "text", []int{1, 2, 3}, true
	fmt.Printf("%#v %#v\n", swapped(small(1), unsafe.Pointer(&n)), swapped(name("a"), unsafe.Pointer(&s)))
	fmt.Printf("%#v %#v\n", swapped(list{9}, unsafe.Pointer(&l)), swapped(open(false), unsafe.Pointer(&t)))

	// And back: a value of the defined type under the Type word of the plain one.
	d, e := small(11), number(1.5)
	fmt.Printf("%#v %#v\n", swapped(int32(1), unsafe.Pointer(&d)), swapped(float64(0), unsafe.Pointer(&e)))
	page := []float64{0, 8, 9}
	fmt.Printf("%#v\n", packEFace(unpackEFace(number(0)).rtype, unsafe.Pointer(&page[1])))
	fmt.Printf("%#v\n", swapped(number(0), unsafe.Add(unsafe.Pointer(&page[0]), 16)))

	// The bits of another number, where a conversion would give 4612811918334230528.
	bits := math.Float64bits(2.5)
	fmt.Printf("%#v %#v\n", swapped(number(0), unsafe.Pointer(&bits)), swapped(int64(0), unsafe.Pointer(&page[1])))
}

func words(v *any) *[2]unsafe.Pointer { return (*[2]unsafe.Pointer)(unsafe.Pointer(v)) }

func set[T any](p *T, v T) { *p = v }

var n8 any = int8(8)

func setWords(p *[2]unsafe.Pointer, v [2]unsafe.Pointer) { *p = v }

func swap[T any](a, b *T) { *a, *b = *b, *a }

// bothWords stores an interface's two words at once, as an array.
func bothWords() {
	n := 7
	var x, y any = 1, "two"
	*words(&x) = *words(&y)
	fmt.Println(x, y)

	x = 1.5
	swap(words(&x), words(&y))
	fmt.Println(x, y)

	y = &n
	set(words(&x), *words(&y))
	fmt.Println(x == any(&n), *x.(*int))

	setWords(words(&x), *words(&n8))
	fmt.Println(x)

	y = nil
	hx, hy := words(&x), words(&y)
	*hx = *hy
	fmt.Println(x, hx[0] == nil, hx[1] == nil)

	*hx, *hy = [2]unsafe.Pointer(unpackWords(number(3))), *hx
	fmt.Println(x, y)

	var s stringer = number(4)
	*(*[2]unsafe.Pointer)(unsafe.Pointer(&x)) = [2]unsafe.Pointer{unpackEFace(s).rtype, unpackEFace(s).data}
	fmt.Println(x)
}

func unpackWords(v any) []unsafe.Pointer { return words(&v)[:] }

func main() {
	p := &point{1, 2}
	m := map[string]int{"a": 1}

	for _, x := range []any{int32(1), "s", point{3, 4}, p, m, nil} {
		agree := unpackEFace(x).rtype == unpackEFace(reflect.TypeOf(x)).data
		fmt.Printf("%T reflect agrees %v\n", x, agree)
	}

	fmt.Println("typeOf same type", typeOf(int32(1)) == typeOf(int32(2)))
	fmt.Println("typeOf other type", typeOf(int32(1)) == typeOf(int64(1)))
	fmt.Println("typeOf pointer vs value", typeOf(p) == typeOf(point{}))
	fmt.Println("typeOf nil", typeOf(nil) == nil)

	fmt.Println("round trip int32", valueOfIface(int32(7)).getIface() == any(int32(7)))
	fmt.Println("round trip string", valueOfIface("str").getIface() == any("str"))
	fmt.Println("round trip struct", valueOfIface(point{5, 6}).getIface() == any(point{5, 6}))
	fmt.Println("round trip pointer", valueOfIface(p).getIface() == any(p))
	fmt.Println("round trip map", valueOfIface(m).getIface().(map[string]int)["a"])
	fmt.Println("round trip nil", valueOfIface(nil).getIface() == nil)

	packed := packEFace(unpackEFace(p).rtype, unsafe.Pointer(p))
	fmt.Println("pack pointer", packed == any(p), packed.(*point).Y)

	mm := &message{name: "m"}
	ms := messageStateOf(mm)
	ms.atomicMessageInfo = &info{"mi"}
	fmt.Println("message state", mm.state.atomicMessageInfo.name, ms.message() == mm, ms.message().name)

	sameKinds()
	bothWords()
}
