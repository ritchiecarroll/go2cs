package main

import (
	"fmt"
	"unsafe"
)

// An array field whose elements hold arrays themselves: its number, its elements' and those of their fields are at Go's distances
// from the struct, though the elements lie apart from it here. Not so the number of an element's own array, &s.tail[1].a, which
// is its address (docs/KnownIssues.md, the number of an array field's address).
type row struct {
	a [3]int32
	n int32
}

type sheet struct {
	name string
	rows [2]row
	tail [2]row
	n    int64
}

// A struct of numbers that begins with the array. Taking the address of a row of m keeps its arrays apart from it (GO2CS2009).
type numbers struct {
	rows [2]row
	tail [2]row
	m    [2][2]row
}

func rowNumbers(title string, s *sheet) {
	base := uintptr(unsafe.Pointer(s))
	rows, tail := unsafe.Pointer(&s.rows), unsafe.Pointer(&s.tail)
	fmt.Println(title, "arrays", uintptr(rows)-base, uintptr(tail)-base, uintptr(unsafe.Pointer(&s.n))-base, uintptr(tail)-uintptr(rows))
	fmt.Println(title, "elements", num(&s.tail[0])-base, num(&s.tail[1])-base, num(&s.tail[1].n)-base, num(&s.tail[1].a[2])-num(&s.tail[1].a), num(&s.rows[1])-uintptr(rows))
	fmt.Println(title, "moved", uintptr(unsafe.Add(rows, 48))-base, uintptr(unsafe.Add(unsafe.Pointer(&s.rows[1]), 40))-base, uintptr(unsafe.Add(tail, -8))-base,
		uintptr(unsafe.Add(unsafe.Pointer(s), 64)) == uintptr(unsafe.Add(rows, 48)), uintptr(unsafe.Add(rows, 48)) == uintptr(unsafe.Pointer(&s.tail[1])))
	m := map[uintptr]string{base + unsafe.Offsetof(s.tail): "tail", uintptr(unsafe.Pointer(&s.rows[1])): "row"}
	fmt.Println(title, "map", m[uintptr(tail)], m[uintptr(rows)+unsafe.Sizeof(row{})], m[base+32])

	*(*int32)(unsafe.Pointer(uintptr(rows) + 28)) = 1
	*(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&s.rows[0])) + 20)) = 2
	*(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&s.rows[1])) + 16)) = 3
	(*row)(unsafe.Pointer(base + 64)).n = 4
	*(*int32)(unsafe.Add(unsafe.Pointer(&s.rows[1]), 40)) = 5
	*(*int64)(unsafe.Add(rows, 64)) = 6
	fmt.Println(title, "stores", *s)
}

func rowsFirst(title string, o *numbers) {
	base := uintptr(unsafe.Pointer(o))
	last := &o.m[1]
	last[1].n = 1
	fmt.Println(title, uintptr(unsafe.Pointer(&o.rows))-base, uintptr(unsafe.Add(unsafe.Pointer(&o.rows), 48))-base,
		uintptr(unsafe.Add(unsafe.Pointer(o), 48)) == uintptr(unsafe.Add(unsafe.Pointer(&o.rows), 48)), uintptr(unsafe.Pointer(&o.tail[1]))-base, o.m[1][1].n)
}

var packageSheet sheet
var packageNumbers numbers

func rowTables() {
	rowNumbers("rows new", &sheet{name: "s"})
	var s sheet
	rowNumbers("rows var", &s)
	rowNumbers("rows package", &packageSheet)
	several := make([]sheet, 3)
	rowNumbers("rows element", &several[1])

	rowsFirst("first new", new(numbers))
	var o numbers
	rowsFirst("first var", &o)
	rowsFirst("first package", &packageNumbers)
	more := make([]numbers, 2)
	rowsFirst("first element", &more[1])
}
