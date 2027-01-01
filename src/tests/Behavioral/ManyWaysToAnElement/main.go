// The element of an array in a struct, reached in 25 ways: each gives the same pointer and the same number.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// Plain has no reference in it, Mixed has one. Both are generic, so that the arrays are apart from the struct in the converted program.
type Plain[T any] struct {
	A   T
	Arr [4]int16
	B   int32
}

type Mixed[T any] struct {
	A   T
	Arr [4]int16
	B   string
}

func at(u uintptr) unsafe.Pointer { return unsafe.Pointer(u) }

type way struct {
	name string
	of   func() *int16
}

func ways[S any](x *S, offset uintptr) []way {
	start := offset - 4 // Arr[2] is asked
	arr := func() reflect.Value { return reflect.ValueOf(x).Elem().FieldByName("Arr") }
	elem := func() reflect.Value { return arr().Index(2) }
	up := unsafe.Pointer(x)

	return []way{
		{"moved from the struct", func() *int16 { return (*int16)(unsafe.Add(up, offset)) }},
		{"the struct's number and the offset", func() *int16 { return (*int16)(at(uintptr(up) + offset)) }},
		{"the same in one expression", func() *int16 { return (*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(x)) + offset)) }},
		{"reflect's pointer", func() *int16 { return elem().Addr().Interface().(*int16) }},
		{"UnsafeAddr, kept", func() *int16 { return (*int16)(at(elem().UnsafeAddr())) }},
		{"Pointer, kept", func() *int16 { return (*int16)(at(elem().Addr().Pointer())) }},
		{"UnsafePointer", func() *int16 { return (*int16)(elem().Addr().UnsafePointer()) }},
		{"UnsafeAddr", func() *int16 { return (*int16)(unsafe.Pointer(elem().UnsafeAddr())) }},
		{"Pointer", func() *int16 { return (*int16)(unsafe.Pointer(elem().Addr().Pointer())) }},
		{"moved by nothing", func() *int16 { return (*int16)(unsafe.Add(unsafe.Pointer((*int16)(unsafe.Add(up, offset))), 0)) }},
		{"its number, moved by nothing", func() *int16 { return (*int16)(at(uintptr(unsafe.Pointer((*int16)(unsafe.Add(up, offset)))) + 0)) }},
		{"moved from an element before", func() *int16 { return (*int16)(unsafe.Add(unsafe.Pointer((*int16)(unsafe.Add(up, start))), 4)) }},
		{"the number of an element before", func() *int16 { return (*int16)(at(uintptr(unsafe.Pointer((*int16)(unsafe.Add(up, start)))) + 4)) }},
		{"moved back from behind", func() *int16 { return (*int16)(unsafe.Add(unsafe.Add(up, offset+2), -2)) }},
		{"made as another type first", func() *int16 { return (*int16)(unsafe.Pointer((*int8)(at(elem().UnsafeAddr())))) }},
		{"UnsafeAddr of the array, moved", func() *int16 { return (*int16)(unsafe.Add(unsafe.Pointer(arr().UnsafeAddr()), 4)) }},
		{"UnsafeAddr of the array, its number", func() *int16 { return (*int16)(at(arr().UnsafeAddr() + 4)) }},
		{"through an array pointer", func() *int16 { return &(*[4]int16)(unsafe.Add(up, start))[2] }},
		{"through unsafe.Slice", func() *int16 { return &unsafe.Slice((*int16)(unsafe.Add(up, start)), 4)[2] }},
		{"UnsafePointer of the array", func() *int16 { return (*int16)(unsafe.Add(arr().Addr().UnsafePointer(), 4)) }},
		{"Pointer of the array", func() *int16 { return (*int16)(unsafe.Add(unsafe.Pointer(arr().Addr().Pointer()), 4)) }},
		{"the array's own pointer", func() *int16 { return (*int16)(unsafe.Add(unsafe.Pointer(arr().Addr().Interface().(*[4]int16)), 4)) }},
		{"a slice of the array", func() *int16 { return &arr().Slice(0, 4).Interface().([]int16)[2] }},
		{"a slice converted to an array", func() *int16 {
			return &arr().Slice(0, 4).Convert(reflect.TypeFor[*[4]int16]()).Interface().(*[4]int16)[2]
		}},
	}
}

// ask takes every pair of ways on a new variable, since an answer could depend on what was asked before, and counts the
// pairs that agree. The pointer that the compiler makes, &x.Arr[2], is the last of the ways.
func ask[S any](what string, mk func() (*S, func() *int16), offset uintptr) {
	pair := func(i, j int) (string, string, *int16, *int16) {
		x, direct := mk()
		all := append(ways(x, offset), way{"the variable's own", direct})
		return all[i].name, all[j].name, all[i].of(), all[j].of()
	}

	var typed, bare, typedKey, bareKey, number, stored int
	n := len(ways(new(S), offset)) + 1

	for i := range n {
		for j := range n {
			if _, _, p, q := pair(i, j); p == q {
				typed++
			}

			if _, _, p, q := pair(i, j); unsafe.Pointer(p) == unsafe.Pointer(q) {
				bare++
			}

			if _, _, p, q := pair(i, j); (map[*int16]bool{p: true})[q] {
				typedKey++
			}

			if _, _, p, q := pair(i, j); (map[unsafe.Pointer]bool{unsafe.Pointer(p): true})[unsafe.Pointer(q)] {
				bareKey++
			}

			if _, _, p, q := pair(i, j); uintptr(unsafe.Pointer(p)) == uintptr(unsafe.Pointer(q)) {
				number++
			}

			a, b, p, q := pair(i, j)
			*p = 7

			if *q == 7 {
				stored++
			} else {
				fmt.Println(what, "apart:", a, "and", b)
			}
		}
	}

	fmt.Println(what, "pairs:", n*n, "==:", typed, bare, "keys:", typedKey, bareKey, "numbers:", number, "stores:", stored)
}

func main() {
	offset := unsafe.Offsetof(Plain[int64]{}.Arr) + 4 // the same in each

	ask("no reference", func() (*Plain[int64], func() *int16) {
		x := new(Plain[int64])
		return x, func() *int16 { return &x.Arr[2] }
	}, offset)
	ask("a string", func() (*Mixed[int64], func() *int16) {
		x := new(Mixed[int64])
		return x, func() *int16 { return &x.Arr[2] }
	}, offset)
	ask("no reference, in a slice", func() (*Plain[int64], func() *int16) {
		s := make([]Plain[int64], 3)
		return &s[1], func() *int16 { return &s[1].Arr[2] }
	}, offset)
	ask("a string, in a slice", func() (*Mixed[int64], func() *int16) {
		s := make([]Mixed[int64], 3)
		return &s[1], func() *int16 { return &s[1].Arr[2] }
	}, offset)
	structsInAnArray()
}

type item struct {
	F0 int8
	F1 int16
}

// The program's own pointer, moved from the struct, beside reflect's pointer to the same field of a struct in an array.
func structsInAnArray() {
	x := new(struct {
		A0 float64
		M  [3]item
	})

	for i := range x.M {
		p := (*int8)(unsafe.Add(unsafe.Pointer(x), 8+uintptr(i)*unsafe.Sizeof(item{})))
		q := reflect.ValueOf(x).Elem().Field(1).Index(i).Field(0).Addr().Interface().(*int8)
		*p = int8(i) + 1
		fmt.Println("a struct in an array:", p == q, q == p, map[*int8]int{q: 1}[p], *q)
	}
}
