package main

import (
	"errors"
	"fmt"
	"unsafe"
)

// An interface's two words read as numbers, `(*[2]uintptr)(unsafe.Pointer(&i))`. zerolog asks this way whether the value an
// interface holds is a nil pointer, for every error it logs.
func isNilValue(i interface{}) bool {
	return (*[2]uintptr)(unsafe.Pointer(&i))[1] == 0
}

func isNilError(err error) bool { return (*[2]uintptr)(unsafe.Pointer(&err))[1] == 0 }

func numbers(i any) [2]uintptr { return *(*[2]uintptr)(unsafe.Pointer(&i)) }

type fielded struct {
	n int
	v any
}

func uintptrWords(p *record, m map[string]int, c chan int, f func() int) {
	x := 7
	for _, v := range []any{nil, p, (*record)(nil), record{}, m, map[string]int(nil), namedMap(nil), c, (chan int)(nil), f, (func() int)(nil),
		[]int(nil), []int{1}, 0, x, "", "s", 0.0, false, &x, unsafe.Pointer(nil), unsafe.Pointer(&x), namedPointer(nil), (*error)(nil),
		struct{}{}, [0]int{}, [1]*int{}, [1]*int{&x}, holder{}, holder{p}} {
		w := numbers(v)
		fmt.Printf("%T: nil value %v, type word %v, data word %v\n", v, isNilValue(v), w[0] != 0, w[1] != 0)
	}
	var none *failure
	fmt.Println("errors:", isNilError(nil), isNilError(none), isNilError(&failure{}), isNilError(errors.New("x")))

	// One type has one number, and a pointer's word is the pointer's own number, which a collection does not change.
	a, b := numbers(1), numbers(2)
	fmt.Println("types:", a[0] == b[0], a[0] == numbers("s")[0], a[0] == uintptr(words(3).typ))
	var held any = &x
	word := numbers(held)
	fmt.Println("pointer number:", word[1] == uintptr(unsafe.Pointer(&x)), numbers(m)[1] == uintptr(load(unsafe.Pointer(&m))))
	var value any = record{Name: "value", N: 9}
	first := numbers(value)
	collect()
	other := value
	fmt.Println("after a collection:", numbers(held) == word, numbers(value) == first, numbers(other) == first)
	number := (*[2]uintptr)(unsafe.Pointer(&value))[1]
	fmt.Println("read back:", (*record)(unsafe.Pointer(number)).Name, (*record)(unsafe.Pointer(number)).N)
	n := any(41)
	fmt.Println("read back:", *(*int)(unsafe.Pointer((*[2]uintptr)(unsafe.Pointer(&n))[1])))

	// The variable is read when the word is, at an index known only then, and inside a struct.
	s := fielded{n: 1}
	for i := range 2 {
		fmt.Print((*[2]uintptr)(unsafe.Pointer(&s.v))[i] == 0, " ")
	}
	s.v = p
	for i := range 2 {
		fmt.Print((*[2]uintptr)(unsafe.Pointer(&s.v))[i] == 0, " ")
	}
	fmt.Println((*[2]uintptr)(unsafe.Pointer(&s.v))[1] == uintptr(unsafe.Pointer(p)))
	outOfRange(p, 2)

	// Two words that are no interface read, store and step in place.
	pair := [4]uintptr{1, 2, 3, 4}
	q := unsafe.Pointer(&pair[1])
	(*[2]uintptr)(q)[0] = 20
	(*[2]uintptr)(q)[1] += 5
	(*[2]uintptr)(q)[1]++
	(*[2]uintptr)(q)[0], x = (*[2]uintptr)(q)[1], int((*[2]uintptr)(q)[0])
	*&(*[2]uintptr)(q)[1] += 100
	fmt.Println("words of an array:", pair, x, (*[2]uintptr)(q)[1], *(*[2]uintptr)(q))
}

func outOfRange(v any, i int) {
	defer func() { fmt.Println("index:", recover()) }()
	fmt.Println((*[2]uintptr)(unsafe.Pointer(&v))[i])
}

type failure struct{ code int }

func (*failure) Error() string { return "failure" }
