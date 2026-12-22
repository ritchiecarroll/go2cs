// reflect.Copy and reflect.AppendSlice copy each element's value, as the built-in copy and append do: an array element
// of the destination is not the source's, and source and destination may overlap.
package main

import (
	"fmt"
	"reflect"
)

type point struct {
	Name string
	At   [2]int
}

type grid [2][2]int

type rows [][2]int

type table [3][2]int

type digest [4]byte

type signed struct {
	Sum digest
}

type empty struct{}

func copyOf(dst, src any) int {
	return reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(src))
}

func slices() {
	src := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	dst := make([][2]int, 2)
	kept := dst[0][:]
	n := copyOf(dst, src)
	src[0][0] = 9
	fmt.Println("copy", n, dst, src, kept)
	kept[1] = 7
	fmt.Println("a slice of the element", dst, src)
}

func elements() {
	points := []point{{"a", [2]int{1, 2}}}
	pointsTo := make([]point, 1)
	copyOf(pointsTo, points)
	points[0].At[0], points[0].Name = 9, "b"
	fmt.Println("struct", pointsTo, points)

	grids := []grid{{{1, 2}, {3, 4}}}
	gridsTo := make([]grid, 1)
	copyOf(gridsTo, grids)
	grids[0][1][0] = 9
	fmt.Println("nested", gridsTo, grids)

	named := rows{{1, 2}}
	namedTo := make(rows, 1)
	copyOf(namedTo, named)
	named[0][1] = 9
	fmt.Println("defined slice", namedTo, named)

	pointers := [][1]*int{{new(int)}}
	pointersTo := make([][1]*int, 1)
	copyOf(pointersTo, pointers)
	*pointers[0][0] = 5
	pointers[0][0] = nil
	fmt.Println("pointers", *pointersTo[0][0], pointers[0][0] == nil)

	anys := []any{[2]int{1, 2}, "s", nil}
	anysTo := make([]any, 3)
	copyOf(anysTo, anys)
	fmt.Println("interface", anysTo)
	fmt.Println("empty struct", copyOf(make([]empty, 3), make([]empty, 2)))
}

func arrays() {
	src := table{{1, 2}, {3, 4}, {5, 6}}
	var dst table
	fromSlice := reflect.Copy(reflect.ValueOf(&dst).Elem(), reflect.ValueOf(src[1:]))
	src[1][0] = 9
	fmt.Println("to an array", fromSlice, dst, src)

	to := make([][2]int, 3)
	reflect.Copy(reflect.ValueOf(to), reflect.ValueOf(&src).Elem())
	src[2][0] = 8
	fmt.Println("from an array", to, src)

	var sum digest
	fmt.Println("defined array", reflect.Copy(reflect.ValueOf(&sum).Elem(), reflect.ValueOf([]byte("abcde"))), sum)
	var s signed
	reflect.Copy(reflect.ValueOf(&s).Elem().Field(0), reflect.ValueOf("wxyz"))
	sums := make([]digest, 2)
	reflect.Copy(reflect.ValueOf(sums).Index(1), reflect.ValueOf(&s.Sum).Elem())
	s.Sum[0] = 0
	fmt.Println("a field and an element", s, sums)
}

func overlap() {
	up := []int{1, 2, 3, 4}
	copyOf(up[1:], up)
	down := []int{1, 2, 3, 4}
	copyOf(down, down[1:])
	fmt.Println("overlap", up, down)

	upArrays := [][2]int{{1, 1}, {2, 2}, {3, 3}}
	copyOf(upArrays[1:], upArrays)
	upArrays[0][0] = 9
	downArrays := [][2]int{{1, 1}, {2, 2}, {3, 3}}
	copyOf(downArrays, downArrays[1:])
	downArrays[2][0] = 9
	fmt.Println("overlapping arrays", upArrays, downArrays)

	copyOf(upArrays, upArrays)
	fmt.Println("onto itself", upArrays)
}

func appendSlice() {
	src := [][2]int{{1, 2}, {3, 4}}
	grown := reflect.AppendSlice(reflect.ValueOf([][2]int{{0, 0}}), reflect.ValueOf(src)).Interface().([][2]int)
	src[0][0] = 9
	fmt.Println("append", grown, src)

	room := make([][2]int, 1, 4)
	within := reflect.AppendSlice(reflect.ValueOf(room), reflect.ValueOf(src)).Interface().([][2]int)
	src[1][1] = 8
	fmt.Println("append in place", within, room[:3], src)

	within = reflect.AppendSlice(reflect.ValueOf(within), reflect.ValueOf(within[:1])).Interface().([][2]int)
	within[0][0] = 5
	fmt.Println("append itself", within)
}

func main() {
	slices()
	elements()
	arrays()
	overlap()
	appendSlice()

	text := make([]byte, 3)
	fmt.Println("string", reflect.Copy(reflect.ValueOf(text), reflect.ValueOf("héllo")), text)

	mismatch([]int{1}, []string{"a"})
	mismatch([][2]int{{1, 2}}, [][3]int{{1, 2, 3}})
	mismatch([]digest{{}}, [][4]byte{{}})
}

func mismatch(dst, src any) {
	defer func() { fmt.Println(recover()) }()
	copyOf(dst, src)
}
