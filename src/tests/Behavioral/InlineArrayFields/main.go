// Guards Go arrays held INLINE in a struct the converter admits (I0, docs/phase4/DESIGN-array-value-storage.md 7.7):
// each struct below is converted whole through unsafe.Pointer, so its arrays are go.arrays members laid out at Go's
// offsets, and a [0]T is an alignment carrier. A view over raw bytes reads and writes Go's own bytes; len, cap, both
// ranges, an array literal (keyed too) and fmt of a boxed array all read as Go's. An inline array boxed into an
// interface crosses as a copy in the one representation every Go [N]T has there, nested arrays deep: a type switch,
// interface ==, a map key and reflect see it, and a later write to the field does not reach the box.
//
// An array literal STORED into another package's inline field (`m.Multiaddr = [4]byte{…}`, x/net ipv4 over x/sys/unix's
// IPMreqn) is the member's constructor, as a struct literal's field init already is: golib's array<T> in-place copy,
// `.Assign(array<byte>(…))`, is no member of a go.arrays type (CS1929). Positional and keyed literals both.
// An array literal COMPARED with such a field (`==`, `!=`, either operand order) or matched as a case of a switch on
// it is the member's constructor too: golib's array<T> has no == with a go.arrays member (CS0019, x/sys's windows
// tests).
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"InlineArrayFields/mreqn"
)

type Plain struct{ N int32 }

type Holder struct {
	P   Plain
	Buf [8]byte
}

type S22 struct {
	FforceAlignment [0]int16
	Fa              [5]int8
	Fpad            [1]byte
}

type Named struct {
	FnName  uint8
	FzName  [7]int8
	FrLimit float32
}

type Grid struct {
	Cells [2][3]int16
	Off   [4]uint8
}

func view(p unsafe.Pointer) *Holder { return (*Holder)(p) }

func s22(p unsafe.Pointer) *S22 { return (*S22)(p) }

func named(p unsafe.Pointer) *Named { return (*Named)(p) }

func grid(p unsafe.Pointer) *Grid { return (*Grid)(p) }

func box(v any) any { return v }

// PairHolder holds pair.go's Pair by value beside an array, converted whole through unsafe.Pointer.
type PairHolder struct {
	P Pair
	B [4]byte
}

func pairView(p unsafe.Pointer) *PairHolder { return (*PairHolder)(p) }

func main() {
	var raw [16]byte
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	h := view(unsafe.Pointer(&raw[0]))
	n := len(h.Buf) + cap(h.Buf)
	for i := range h.Buf {
		h.Buf[i] += byte(i)
	}
	for i, b := range h.Buf {
		n += i * int(b)
	}
	h.Buf[2] += 3
	fmt.Println(n, h.P.N, h.Buf[0], h.Buf[7], raw[6], raw[11])
	fmt.Println(h.Buf)
	fmt.Printf("%v %d\n", h.Buf, unsafe.Sizeof(*h))

	s := s22(unsafe.Pointer(&raw[0]))
	s.Fa[1] = -2
	fmt.Println(unsafe.Sizeof(*s), unsafe.Alignof(*s), s.Fa[0], s.Fa[1], raw[1])

	x := Named{FnName: 6, FzName: [7]int8{'s', 'e', 'c', 'o', 'n', 'd'}, FrLimit: 4.5}
	fmt.Println(x.FnName, x.FzName[0], x.FzName[5], x.FzName[6], x.FrLimit, unsafe.Sizeof(x))
	_ = named

	g := Grid{Cells: [2][3]int16{{1, 2, 3}, {4, 5, 6}}, Off: [4]uint8{1: 7, 9}}
	b := box(g.Off)
	g.Off[1] = 0
	fmt.Println(b, g.Off, box(g.Cells) == box([2][3]int16{{1, 2, 3}, {4, 5, 6}}))
	switch v := box(g.Cells[1]).(type) {
	case [3]int16:
		fmt.Println("[3]int16", v[0], v[2])
	default:
		fmt.Println("other", v)
	}
	m := map[any]int{box(g.Cells[0]): 1}
	fmt.Println(m[[3]int16{1, 2, 3}], reflect.ValueOf(g.Off).Cap(), reflect.ValueOf(g.Cells).Index(1).Len())
	fmt.Printf("%T %v\n", g.Cells, g.Cells[1])
	_ = grid

	pr := [12]byte{1, 0, 0, 0, 2, 0, 0, 0, 9, 8, 7, 6}
	ph := pairView(unsafe.Pointer(&pr[0]))
	fmt.Println(ph.P.X, ph.P.Y, ph.B[0], ph.B[3], unsafe.Sizeof(*ph))

	var mq mreqn.Mreqn
	grp := []byte{224, 0, 0, 1}
	mq.Multiaddr = [4]byte{grp[0], grp[1], grp[2], grp[3]}
	mq.Address = [4]byte{3: 9}
	mq.Ifindex = 2
	mb := mreqn.Bytes(&mq)
	fmt.Println(mq.Multiaddr[0], mq.Multiaddr[3], mq.Address[3], mb[0], mb[7], mb[8], len(mb))
	fmt.Println(mq.Multiaddr == [4]byte{224, 0, 0, 1}, [4]byte{} != mq.Address, mq.Address == [4]byte{3: 8})
	switch mq.Multiaddr {
	case [4]byte{224, 0, 0, 2}:
		fmt.Println("all routers")
	case [4]byte{224, 0, 0, 1}:
		fmt.Println("all hosts")
	default:
		fmt.Println("other group")
	}

	foreignReads()

	throughUnnamed()
	intoGrid()
	afterPrint()
	throughReflect()
}

// Frame's fields are structs of unnamed types, which hold arrays.
type Frame struct {
	N int16
	T struct {
		A [2]uint16
		B [2]Point
		C [2][2]uint16
	}
	R struct{ K [3]int32 }
}

type Point struct{ X, Y uint16 }

// A store through a pointer to a struct of an unnamed type, below an element of its array: `u.B[1].Y = 5` with u := &f.T. It was made to a
// copy of the struct and lost.
func throughUnnamed() {
	f := &Frame{}
	fmt.Print(*(*int16)(unsafe.Pointer(f)), " ")
	u, r := &f.T, &f.R
	u.A[1] = 2
	u.A[1]++
	u.B[1].Y = 5
	u.B[1].Y++
	u.B[0].X = 7
	u.C[1][0] = 8
	u.C[1][0] <<= 1
	for i := range r.K {
		r.K[i] = int32(i) + 1
	}
	fmt.Println(f.T.A[0], f.T.A[1], f.T.B[0].X, f.T.B[1].Y, f.T.C[1][0], f.R.K[2], u.B[1].Y, u.C[1][0])
}

// Raster holds an array of arrays.
type Raster struct {
	N    int16
	Rows [3][2]float32
}

// An address in the array of arrays, counted from a struct around it that has a pointer beside it.
func intoGrid() {
	r := &Raster{}
	fmt.Print(*(*float32)(unsafe.Add(unsafe.Pointer(r), 8)), " ")
	s := struct {
		P *int
		R Raster
	}{}
	*(*float32)(unsafe.Add(unsafe.Pointer(&s), 16)) = 3
	row := (*[2]float32)(unsafe.Add(unsafe.Pointer(&s), 28))
	row[1] = 4
	fmt.Println(s.R.Rows[0][1], s.R.Rows[2][1], *row)
}

// Cell is a struct in an array of a struct.
type Cell struct{ V [2]int64 }

// Board and Shelf hold cells, in an array of arrays and in an array.
type Board struct {
	N     int64
	Cells [2][3]Cell
}

type Shelf struct {
	N     int64
	Cells [3]Cell
}

// A pointer to an array inside of an element, made after fmt went over the struct.
func afterPrint() {
	var words [13]int64
	words[0] = 1
	b, h := new(Board), new(Shelf)
	board, shelf := (*Board)(unsafe.Pointer(&words[0])), (*Shelf)(unsafe.Pointer(&words[0]))
	*b, *h = *board, *shelf
	fmt.Print(len(fmt.Sprintf("%+v", b)), len(fmt.Sprintf("%+v", h)), " ")
	p := (*[2]int64)(unsafe.Add(unsafe.Pointer(b), 24))
	q := (*[2]int64)(unsafe.Add(unsafe.Pointer(h), 24))
	x, y := &p[1], &q[1]
	*x, *y = 7, 8
	fmt.Println(b.Cells[0][1].V, h.Cells[1].V, p[1], q[1])
}

// Sample holds one array, of which the program takes no address itself.
type Sample struct {
	N int64
	K [6]int32
}

// A pointer that reflect gave to an array, converted to one to an array of another length.
func throughReflect() {
	var words [4]int64
	words[1] = 2<<32 | 1
	s := new(Sample)
	*s = *(*Sample)(unsafe.Pointer(&words[0]))
	k := reflect.ValueOf(s).Elem().Field(1)
	at := unsafe.Pointer(k.UnsafeAddr())
	p := (*[2]int32)(at)
	p[1]++
	a, sum := *p, int32(0)
	for _, v := range *p {
		sum += v
	}
	fmt.Println(a, len(p[:]), cap(p[:]), sum, p, reflect.ValueOf(p).Elem().Len(), *(*[2]int32)(at) == [2]int32{1, 3})
	*(*[2]int32)(k.Addr().UnsafePointer()) = [2]int32{8, 9}
	fmt.Println(*(*[3]int32)(at), k.Interface(), (*[3]int64)(at)[0])
}
