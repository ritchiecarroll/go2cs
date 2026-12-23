package main

import (
	"fmt"
	"maps"
	"unsafe"
)

// Guards the zero value and size of a generic's type parameter when the type argument is an ARRAY.
// A C# array<E> carries its Go length in the instance, so a type parameter instantiated with [N]E
// has no length to read in `var x T` or `new(T)`: before the array-dims companion both read as a
// length-0 array and unsafe.Sizeof answered 0. runtime's testFreegc[[16]byte] has this shape.

type holder struct {
	a [4]byte
}

func z[T any]() (uintptr, uintptr) {
	var x T
	p := new(T)
	return unsafe.Sizeof(x), unsafe.Sizeof(*p)
}

func zeroLen[T any]() int {
	var x T
	return len(fmt.Sprint(x))
}

// A result named in the signature is declared at its zero before the body runs, so it needs the companion too.
func named[T any]() (r T) {
	return
}

// A BLANK result named in the signature is declared at its zero as well, and a naked return hands that zero back.
func blank[T any]() (_ T, n int) {
	n = 1
	return
}

type withArray struct{ a [2]int }

// The same outside generic code: an array result, and a struct whose field is an array.
func blankArray() (_ [2]int, n int) {
	n = 1
	return
}

func blankStruct() (_ withArray, err error) {
	return
}

func pick[T any](a, b T, first bool) (r T) {
	if first {
		r = a
	} else {
		r = b
	}

	return
}

// The next statement stores over the zero of new(T), so the box is built from the value. A caller with an array and
// callers with other types share the function: all of them read what was stored.
func boxed[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func boxedCopy[T comparable](v T) (T, bool) {
	p := new(T)
	*p = v
	return *p, *p == v
}

func boxes() {
	a := [2]int{1, 2}
	p, q := boxed(a), boxed(5)
	a[0], *q = 9, *q+1
	c, same := boxedCopy([1]string{"s"})
	d, sameInt := boxedCopy(7)
	e, sameStruct := boxedCopy(withArray{[2]int{3, 4}})
	fmt.Println("boxed:", *p, *q, *boxed("text"), *boxed([]int{6}), c, same, d, sameInt, e, sameStruct)
}

type kept[T any] struct{ v T }

// The box is a copy of the value stored in it, as the store makes one: what changes the value later, or the box, leaves the
// other alone, also where T is an array.
func storedApart[T any](v T, change func(*T)) (T, T, T, T) {
	h := &kept[T]{v}
	field := new(T)
	*field = h.v
	change(&h.v)
	param := new(T)
	*param = v
	change(&v)
	local := v
	first := new(T)
	*first = local
	change(first)
	return *field, *param, *first, local
}

func storesApart() {
	fmt.Println(storedApart([2]int{1, 2}, func(p *[2]int) { p[0] += 10 }))
	fmt.Println(storedApart(withArray{[2]int{3, 4}}, func(p *withArray) { p.a[1] += 10 }))
	fmt.Println(storedApart(5, func(p *int) { *p += 10 }))
}

func main() {
	a, b := z[[16]byte]()
	fmt.Println("[16]byte:", a, b)

	a, b = z[[2][3]int32]()
	fmt.Println("[2][3]int32:", a, b)

	a, b = z[holder]()
	fmt.Println("struct holding [4]byte:", a, b)

	a, b = z[int64]()
	fmt.Println("int64:", a, b)

	f := z[[64]byte]
	a, b = f()
	fmt.Println("func value [64]byte:", a, b)

	fmt.Println("zero [3]int prints as", zeroLen[[3]int](), "chars")

	fmt.Println("named result [2]int:", named[[2]int]())
	fmt.Println("named result picked [2]int:", pick([2]int{1, 1}, [2]int{2, 2}, true))
	z, n := blank[[2]int]()
	fmt.Println("blank result [2]int:", z, n)
	za, na := blankArray()
	fmt.Println("blank result of an array type:", za, na)
	zs, err := blankStruct()
	fmt.Println("blank result of a struct holding an array:", zs, err)

	// maps.Equal reads its comma-ok value only on a hit (`!ok || v1 != v2`), so a key missing from the second map
	// builds no zero and Equal answers as Go does.
	m1 := map[string][2]int{"a": {1, 2}}
	fmt.Println("maps.Equal miss:", maps.Equal(m1, map[string][2]int{"b": {1, 2}}))
	fmt.Println("maps.Equal hit:", maps.Equal(m1, map[string][2]int{"a": {1, 2}}))

	elements()
	boxes()
	storesApart()
}
