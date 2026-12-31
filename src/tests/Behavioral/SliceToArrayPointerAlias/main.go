// Regression test: Go's slice-to-array-POINTER conversion `(*[N]T)(s)` must ALIAS the slice's
// storage, while the slice-to-array VALUE conversion `[N]T(s)` must COPY it.
//
// The Go spec (Conversions from slice to array or array pointer) says of the pointer form that
// "the slice and array share their underlying array"; the value form yields an ordinary array
// value. go2cs emitted BOTH through golib's copying `array<T>(slice<T>, nint)` constructor, so
// every write through the pointer form was discarded silently — a valid-but-wrong-answer defect,
// not a compile error.
//
// The corpus witness was image/png's encoder. Its cbTCA8 row loop walks the destination row in
// 4-byte windows,
//
//	d := (*[4]byte)(dst)
//	s := (*[4]byte)(src)
//	... d[0] = ...; d[1] = ...; d[2] = ...; d[3] = s[3]
//
// writing each un-premultiplied pixel through `d`. Against a copy every pixel write went nowhere,
// so any RGBA image that was not fully opaque encoded as an all-zero image (TestWriteRGBA's
// "50/50 Transparent/Opaque RGBA" and "RGBA with variable alpha" subtests).
//
// The window matters as much as the aliasing: the png loop converts `cr[0][1:]` and then re-slices
// it forward, so the pointer's first element is NOT element 0 of the backing store.
package main

import (
	"fmt"
	"unsafe"
)

// writeThrough is the png shape: convert a 4-byte window of an offset slice and write through it.
func writeThrough(dst []byte) {
	d := (*[4]byte)(dst)
	d[0] = 0x11
	d[1] = 0x22
	d[2] = 0x33
	d[3] = 0x44
}

// valueCopy takes the VALUE conversion and mutates it — the original must be untouched.
func valueCopy(src []byte) [4]byte {
	a := [4]byte(src)
	a[0] = 0xff
	return a
}

// premultiplyLike walks a buffer in 4-byte windows exactly as png's encoder does.
func premultiplyLike(dst, src []byte) {
	for ; len(src) >= 4; dst, src = dst[4:], src[4:] {
		d := (*[4]byte)(dst)
		s := (*[4]byte)(src)
		if s[3] == 0x00 {
			d[0], d[1], d[2], d[3] = 0, 0, 0, 0
		} else if s[3] == 0xff {
			copy(d[:], s[:])
		} else {
			d[0] = s[0] / 2
			d[1] = s[1] / 2
			d[2] = s[2] / 2
			d[3] = s[3]
		}
	}
}

type tag [2]byte

func (t tag) first() byte { return t[0] }

// scribble writes its receiver, which is its own copy.
func (t tag) scribble() byte {
	t[0] ^= 0xff
	return t[0]
}

func (t *tag) set(b byte) { t[0] = b }

type cell struct {
	id  int
	tag tag
}

func (c *cell) bump() { c.id++ }

type bumper interface{ bump() }

type cellPointers [1]*cell

type holder struct{ key [4]byte }

func recovered(name string, f func()) {
	defer func() { fmt.Println(name, "panic:", recover()) }()
	f()
}

func four(b []byte) [4]byte { return *(*[4]byte)(b) }

// reads: an array pointer converted from a slice and only read where it stands. `*(*[N]T)(s)` is Go's spelling of
// `[N]T(s)` before Go 1.20, so each is a copy, and s may be the bytes of any variable.
func reads(name string, b []byte) {
	a := *(*[8]byte)(b)
	was := b[1]
	b[1] = 0xee
	fmt.Println(name, "copy", a[1] == was, b[1])
	b[1] = was
	a[0]++
	fmt.Println(name, "apart", a[0] == b[0]+1)

	var v = *(*[2]byte)(b[2:])
	h := holder{key: *(*[4]byte)(b)}
	hs := []holder{{*(*[4]byte)(b[1:])}, {(*(*[4]byte)(b[2:]))}}
	m := map[[4]byte]string{*(*[4]byte)(b): "found"}
	c := make(chan [2]byte, 1)
	c <- *(*[2]byte)(b[6:])
	fmt.Println(name, "values", v, h, hs, m[*(*[4]byte)(b)], <-c, four(b), *(*tag)(b), any(*(*[2]byte)(b)))
	fmt.Println(name, "compared", *(*[4]byte)(b) == [4]byte(b), *(*[4]byte)(b) != *(*[4]byte)(b[1:]))
	sum := 0
	for i, x := range *(*[4]byte)(b) {
		b[3] = 0
		sum += (i + 1) * int(x)
	}
	b[3] = 5
	fmt.Println(name, "ranged", sum, len(*(*[4]byte)(b)))
	switch *(*[2]byte)(b) {
	case [2]byte(b):
		fmt.Println(name, "switch")
	}

	i := 3
	fmt.Println(name, "index", (*[8]byte)(b)[0], (*[8]byte)(b)[i], (*(*[8]byte)(b))[i+1], (*tag)(b)[1])
	first := (*tag)(b[2:]).first
	fmt.Println(name, "method", (*(*tag)(b)).first(), (*tag)(b[1:]).first(), first())
	fmt.Println(name, "own copy", (*tag)(b).scribble(), (*(*tag)(b)).scribble(), (*[1]tag)([]tag{tag(b)})[0].scribble(), b[0])
	big := 0
	for i := range b {
		big += int((*[8]byte)(b)[i])
	}
	fmt.Println(name, "loop", big)
	recovered(name+" short", func() { fmt.Println(*(*[9]byte)(b)) })
	recovered(name+" short index", func() { fmt.Println((*[9]byte)(b)[0]) })
	i = 8
	recovered(name+" index", func() { fmt.Println((*[8]byte)(b)[i]) })
	recovered(name+" nil", func() { fmt.Println(*(*[1]byte)(b[:0:0])) })
}

// written: each of these needs the slice's own storage.
func written() {
	b := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	*(*[2]byte)(b) = [2]byte{10, 20}
	(*(*[4]byte)(b))[2] = 30
	(*[4]byte)(b)[3] += 36
	(*[8]byte)(b)[4]++
	p := &*(*[2]byte)(b[5:])
	p[0] = 60
	q := &(*[8]byte)(b)[6]
	*q = 70
	copy((*(*[8]byte)(b))[7:], []byte{80})
	fmt.Println("written", b, p[0], *q)
	(*(*tag)(b)).set(11)
	(*tag)(b[1:]).set(21)
	*(*[2]byte)(b[2:]), b[4] = [2]byte{31, 41}, 51
	for (*[8]byte)(b)[7] = range 3 {
	}
	for i, x := range (*[3]byte)(b) {
		b[2] = 99
		fmt.Print(i, x, " ")
	}
	fmt.Println(b)

	cells := []cell{{1, tag{1, 2}}, {2, tag{3, 4}}}
	(*[2]cell)(cells)[0].bump()
	(*[2]cell)(cells)[1].tag.set(9)
	(*(*[2]cell)(cells))[1].id = 7
	(*[2]cell)(cells)[0].tag[1]--
	one := (*[2]cell)(cells)[0]
	one.tag[0] = 100
	tags := (*(*[2]cell)(cells))[1].tag
	tags[0] = 100
	all := *(*[2]cell)(cells)
	all[0].tag[0] = 100
	fmt.Println("cells", cells, (*[2]cell)(cells)[1].tag.first(), (*[2]cell)(cells)[0].tag[:])

	rows := [][]int{{1}, {2}}
	(*[2][]int)(rows)[1][0] = 5
	ps := []*cell{{id: 1}}
	(*[1]*cell)(ps)[0].id = 6
	next := func() int { rows[0] = []int{8}; return 0 }
	fmt.Println("through", rows[1], ps[0].id, (*[2][]int)(rows)[next()])
	recovered("nil array", func() { fmt.Println(*(*[0]int)([]int(nil))) })
}

// elements: a method on an element, through a pointer the element holds or through the element's address.
func elements() {
	ps := []*cell{{id: 1}, {id: 2}}
	(*[2]*cell)(ps)[0].bump()
	(*(*[2]*cell)(ps))[0].bump()
	(*cellPointers)(ps)[0].bump()
	(*[2]*cell)(ps)[1].tag.set(9)
	(*[2]*cell)(ps)[1].id = 20
	bs := []bumper{ps[0], ps[1]}
	(*[2]bumper)(bs)[0].bump()
	up, upAny := (*[2]*cell)(ps)[1].bump, (*[2]bumper)(bs)[1].bump
	up()
	upAny()
	func() {
		defer (*[2]*cell)(ps)[0].bump()
		defer (*[2]bumper)(bs)[0].bump()
	}()
	kept := (*[2]*cell)(ps)
	kept[0].bump()
	upKept := kept[1].bump
	upKept()
	fmt.Println("pointer elements", *ps[0], *ps[1], *(*[2]*cell)(ps)[1], (*[2]*cell)(ps)[1].tag.first())

	vs := []cell{{id: 1}, {id: 2}}
	(*[2]cell)(vs)[0].bump()
	upValue := (*[2]cell)(vs)[1].bump
	upValue()
	upValue()
	func() { defer (*[2]cell)(vs)[1].bump() }()
	at := &(*[2]cell)(vs)[0]
	at.id += 10
	id := &(*[2]cell)(vs)[1].id
	*id += 20
	fmt.Println("value elements", vs, at == &vs[0], id == &vs[1].id)

	rows := [][3]int{{1, 2, 3}, {4, 5, 6}}
	n := (*[2][3]int)(rows)[1][2]
	(*[2][3]int)(rows)[1][2] = 60
	(*[2][3]int)(rows)[0][1]++
	row := (*[2][3]int)(rows)[0]
	row[0] = 100
	cut := (*[2][3]int)(rows)[1][:2]
	cut[0] = 40
	fmt.Println("nested", n, rows, row, (*[2][3]int)(rows)[1][0], (*(*[2][3]int)(rows))[1][1])
}

func main() {
	reads("slice", []byte{1, 2, 3, 5, 8, 13, 21, 34})
	k := uint64(0x22150d0805030201)
	reads("view", unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8))
	written()
	elements()

	// 1. Aliasing at a NON-ZERO offset — the png case: the write must land in the backing array.
	buf := make([]byte, 9)
	buf[0] = 0x99
	writeThrough(buf[1:])
	fmt.Println("aliased write:", buf)

	// 2. Reads through the pointer see writes made through the SLICE (the other direction).
	p := (*[4]byte)(buf[1:])
	buf[2] = 0xab
	fmt.Println("read back through pointer:", p[0], p[1], p[2], p[3])

	// 3. The array VALUE conversion is a copy — mutating it leaves the slice alone.
	got := valueCopy(buf[1:])
	fmt.Println("value conversion:", got, "slice unchanged:", buf[1:5])

	// 4. Dereferencing the pointer yields an array VALUE; mutating that copy is not a write-through.
	deref := *p
	deref[1] = 0x00
	fmt.Println("deref copy:", deref, "still through pointer:", p[1])

	// 5. A slice of the pointed-to array aliases the same storage.
	view := p[:]
	view[3] = 0x7f
	fmt.Println("slice of array pointer:", buf[4], "len/cap:", len(view), cap(view))

	// 6. Pointer identity: the array's first element IS the slice's element.
	fmt.Println("element identity:", &p[0] == &buf[1], "windowed identity:", &p[2] == &buf[3])

	// 7. The png-shaped windowed loop over a whole buffer.
	src := []byte{
		0x10, 0x20, 0x30, 0x00,
		0x40, 0x50, 0x60, 0xff,
		0x80, 0x90, 0xa0, 0x40,
	}
	dst := make([]byte, len(src))
	premultiplyLike(dst, src)
	fmt.Println("windowed loop:", dst)

	// 8. len/cap of an aliasing array pointer report the ARRAY's length, not the slice's.
	fmt.Println("array length:", len(p), len(*p))
	fmt.Println("package:", packageFirst(), packageArray)

	// 9. handed to reflect
	reflected()
}

// packageFirst is a method value bound where no statement runs: it copies its receiver there too.
var packageFirst = (*tag)([]byte{42, 43}).first

var packageArray = *(*[2]byte)([]byte{44, 45})
