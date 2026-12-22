// Guards Go's value semantics when copy and append move elements that are arrays, or structs holding an array:
// each moved element is a copy of the source's VALUE, so a later write to either side is never seen by the other.
//
// An array element is a struct over its own storage in C#, so a bulk move of the elements (a span copy) carried
// that storage along and left both slices holding one inner array: `copy(dst, src)` followed by `src[0][1] = 9`
// changed dst too, and so did `src[0] = [2]int{}`, which writes the element in place. copy writes INTO the
// destination's own elements, so a slice taken from one of them beforehand sees the copied values, as in Go.

package main

import (
	"fmt"
	"reflect"
	"sort"
)

type pair struct {
	a [2]int
	n int
}

type grid [][2]int

func main() {
	copyArms()
	overlapArms()
	appendArms()
	structArms()
	otherArms()
	slotArms()
	clearArms()
	nestedMapArms()
	handedOutArms()
	swapArms()
}

func copyArms() {
	src := [][2]int{{1, 2}, {3, 4}}
	dst := make([][2]int, 2)
	copy(dst, src)
	src[0] = [2]int{}
	src[1][1] = 9
	fmt.Println("copy, then writes to src:", dst, src)

	dst[0][0] = 7
	fmt.Println("copy, then a write to dst:", dst, src)

	// A slice of dst's element, taken before the copy, names dst's own storage.
	in := make([][2]int, 1)
	q := in[0][:]
	copy(in, [][2]int{{5, 6}})
	fmt.Println("slice of an element taken before the copy:", q, in)
	in[0][1] = 8
	fmt.Println("...and after a write through the element:", q, in)

	// Nested arrays copy all the way down.
	n1 := [][2][2]int{{{1, 2}, {3, 4}}}
	n2 := make([][2][2]int, 1)
	copy(n2, n1)
	n1[0][1][0] = 9
	fmt.Println("nested arrays:", n2, n1)

	// The source an array's slice.
	var arr [2][2]int
	arr[0] = [2]int{1, 1}
	from := make([][2]int, 2)
	copy(from, arr[:])
	arr[0][0] = 5
	fmt.Println("from an array:", from, arr)

	// A named slice type.
	g := grid{{1, 2}}
	h := make(grid, 1)
	copy(h, g)
	g[0][0] = 9
	fmt.Println("named slice:", h, g)
}

func overlapArms() {
	up := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	copy(up[1:], up)
	fmt.Println("overlap, destination above:", up)
	up[0][0] = 9
	up[1][1] = 8
	fmt.Println("...then writes to two elements:", up)

	down := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	copy(down, down[1:])
	fmt.Println("overlap, destination below:", down)
	down[2][0] = 9
	down[1][1] = 8
	fmt.Println("...then writes to two elements:", down)
}

func appendArms() {
	src := [][2]int{{3, 4}, {5, 6}}
	cl := append([][2]int(nil), src...)
	src[0] = [2]int{}
	src[1][0] = 9
	fmt.Println("append to nil, then writes to src:", cl, src)

	// Growth moves the old elements into new storage.
	old := [][2]int{{1, 2}}
	grown := append(old, [2]int{3, 4})
	old[0][1] = 9
	fmt.Println("growth, then a write to the old slice:", grown, old)
	grown[0][0] = 7
	fmt.Println("...and a write to the grown one:", grown, old)

	// Growth by a spread.
	more := [][2]int{{5, 6}}
	grown2 := append(old, more...)
	more[0][1] = 0
	old[0][0] = 0
	fmt.Println("growth by a spread, then writes to both sources:", grown2, old, more)

	// Within capacity: the spread's values land in the shared backing.
	base := make([][2]int, 1, 4)
	add := [][2]int{{1, 2}}
	in := append(base, add...)
	add[0][0] = 9
	fmt.Println("in capacity, then a write to the spread:", in, add)

	// A variadic pack spread into append, and copied from.
	packed := addAll(nil, src...)
	src[0][1] = 5
	fmt.Println("variadic pack appended:", packed, src)

	filled := make([][2]int, 2)
	fill(filled, src...)
	src[1][1] = 4
	fmt.Println("variadic pack copied:", filled, src)

	// One element appended (the converter's own copy) stays right.
	one := [2]int{1, 2}
	single := append([][2]int{}, one)
	one[0] = 9
	fmt.Println("one element:", single, one)
}

func addAll(dst [][2]int, more ...[2]int) [][2]int {
	return append(dst, more...)
}

func fill(dst [][2]int, v ...[2]int) {
	copy(dst, v)
}

func structArms() {
	src := []pair{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	dst := make([]pair, 2)
	copy(dst, src)
	src[0].a[1] = 9
	src[1] = pair{}
	fmt.Println("structs copied, then writes to src:", dst, src)

	cl := append([]pair(nil), dst...)
	dst[0].a[0] = 7
	fmt.Println("structs appended to nil, then a write to the source:", cl, dst)

	old := []pair{{[2]int{1, 2}, 1}}
	grown := append(old, pair{[2]int{3, 4}, 2})
	old[0].a[1] = 9
	fmt.Println("structs grown, then a write to the old slice:", grown, old)
}

func otherArms() {
	// Conversion of a slice to an array copies the elements.
	s := [][2]int{{1, 2}, {3, 4}}
	a := [2][2]int(s)
	s[0][0] = 9
	fmt.Println("slice to array:", a, s)

	// A pointer to a slice's element names the slice's storage after a copy into it.
	dst := make([][2]int, 1)
	p := &dst[0]
	copy(dst, [][2]int{{4, 5}})
	p[1] = 6
	fmt.Println("element pointer:", *p, dst)
}

// An append within capacity stores INTO the shared backing's elements, so a slice, an element pointer or a pointer to
// the element taken beforehand names the appended value afterwards.
func slotArms() {
	rows := [][2]int{{1, 2}, {3, 4}}
	r1 := rows[1][:]
	e1 := &rows[1][1]
	p1 := &rows[1]
	rows = append(rows[:1], [2]int{5, 6})
	fmt.Println("append in place, read through old views:", r1, *e1, *p1)
	r1[0] = 9
	*e1 = 8
	fmt.Println("...and written through them:", rows, r1, *p1)

	// Several elements, and a value that stays the caller's own.
	two := [][2]int{{1, 2}, {3, 4}}
	v0, v1 := two[0][:], two[1][:]
	x := [2]int{5, 6}
	two = append(two[:0], x, [2]int{7, 8})
	x[0] = 0
	v0[1], v1[1] = 60, 80
	fmt.Println("several appended in place:", two, v0, v1, x)

	// An array field of a struct element.
	es := []pair{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	f := es[1].a[:]
	es = append(es[:1], pair{[2]int{5, 6}, 7})
	f[0] = 9
	fmt.Println("a struct element's array:", es, f)

	// Nested arrays, down to the inner row.
	ns := [][2][2]int{{{1, 2}, {3, 4}}}
	in := ns[0][1][:]
	ns = append(ns[:0], [2][2]int{{5, 6}, {7, 8}})
	in[0] = 9
	fmt.Println("nested arrays:", ns, in)

	// The element appended is read from the slot's own backing.
	self := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	s2 := self[1][:]
	self = append(self[:1], self[2])
	s2[0] = 9
	fmt.Println("an element of the same backing:", self, self[:3], s2)
	self = append(self[:1], self[1])
	s2[1] = 8
	fmt.Println("the slot's own element:", self, s2)

	// Spare capacity that was never written takes the value, and stays apart from it.
	room := make([][2]int, 0, 4)
	y := [2]int{1, 2}
	room = append(room, y, y)
	y[0] = 9
	room[0][1] = 7
	fmt.Println("spare capacity:", room, y)
}

func clearArms() {
	rows := [][2]int{{1, 2}, {3, 4}}
	r1 := rows[1][:]
	p1 := &rows[1]
	clear(rows)
	fmt.Println("clear, read through old views:", rows, r1, *p1)
	r1[0] = 7
	fmt.Println("...and written through one:", rows, r1, *p1)

	es := []pair{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	f := es[1].a[:]
	clear(es[1:])
	f[1] = 7
	fmt.Println("clear of struct elements:", es, f)
}

// A map element reached through a slice, a map or an array holds a copy of the array stored into it.
func nestedMapArms() {
	row := [2]int{1, 2}
	ms := []map[int][2]int{{}, {}}
	ms[1][0] = row
	mm := map[string]map[int][2]int{"a": {}}
	mm["a"][0] = row
	am := [1]map[int]pair{{}}
	pr := pair{row, 1}
	am[0][5] = pr
	row[0] = 9
	pr.a[1] = 9
	fmt.Println("map elements, then writes to the sources:", ms, mm, am, row, pr)

	ms[0][1] = ms[1][0]
	from := ms[1][0]
	from[0] = 5
	ms[1][0] = from
	fmt.Println("one map element stored into another:", ms, from)
}

func twice[T any](t T) (T, T) {
	return t, t
}

func boxed[T any](t T) (T, any) {
	return t, any(t)
}

// A panic value, and each result of a repeated return, is a copy of its own.
func handedOutArms() {
	arr := [2]int{1, 2}
	func() {
		defer func() {
			arr[0] = 9
			fmt.Println("recovered, after a write to the array:", recover(), arr)
		}()
		panic(arr)
	}()

	a, b := twice([2]int{1, 2})
	a[0] = 9
	fmt.Println("one array returned twice:", a, b)

	p, q := twice(pair{[2]int{1, 2}, 3})
	q.a[1] = 9
	fmt.Println("one struct returned twice:", p, q)

	c, d := boxed([2]int{1, 2})
	c[1] = 9
	fmt.Println("returned and boxed:", c, d)
}

// sort.Slice and reflect.Swapper exchange the elements' values, so a slice or a pointer taken from an element names
// what the swap put there. reflect's Clear zeroes each element where it is.
func swapArms() {
	rows := [][2]int{{3, 1}, {1, 2}, {2, 3}}
	r0, p2 := rows[0][:], &rows[2]
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	fmt.Println("sort.Slice, read through old views:", rows, r0, *p2)
	r0[1], p2[1] = 20, 30
	fmt.Println("...and written through them:", rows, r0, *p2)

	es := []pair{{[2]int{3, 4}, 2}, {[2]int{1, 2}, 1}}
	f := es[0].a[:]
	sort.SliceStable(es, func(i, j int) bool { return es[i].n < es[j].n })
	f[1] = 9
	fmt.Println("struct elements:", es, f)

	swap := reflect.Swapper(rows)
	swap(0, 2)
	swap(1, 1)
	fmt.Println("reflect.Swapper:", rows, r0, *p2)

	reflect.ValueOf(rows).Clear()
	fmt.Println("reflect clear:", rows, r0, *p2)
	r0[0] = 7
	fmt.Println("...and a write through an old view:", rows, r0, *p2)
	rows[1][1] = 8
	fmt.Println("...and one element apart from the rest:", rows)
}
