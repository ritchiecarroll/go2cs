// A nil pointer to an array, converted from a nil unsafe.Pointer or from the number 0, keeps the
// array's length in its type, as the language's own nil (*[N]T)(nil) does.
//
// Every form reaches an array door that is handed N, and reads Go's length: an element without
// references (ToArray), and one that holds references or is an array, whose inner lengths the
// call lists too (ToArrayOf).
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type rec struct {
	a, b int32
}

func fromParameter(p unsafe.Pointer) *[4]byte {
	return (*[4]byte)(p)
}

func show(name string, p any, isNil bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "refused:", r)
		}
	}()
	t := reflect.TypeOf(p)
	fmt.Printf("%s: nil=%v len=%d type=%s\n", name, isNil, t.Elem().Len(), t)
}

func main() {
	var np unsafe.Pointer
	var zero uintptr

	literal := (*[4]byte)(unsafe.Pointer(nil))
	variable := (*[4]byte)(np)
	number := (*[4]byte)(unsafe.Pointer(zero))
	parameter := fromParameter(nil)
	records := (*[3]rec)(np)
	words := (*[4]uintptr)(np)
	pointers := (*[4]*int)(np)
	strs := (*[2]string)(np)
	nested := (*[2][3]int32)(np)
	language := (*[4]byte)(nil)

	show("unsafe.Pointer(nil)", literal, literal == nil)
	show("nil variable", variable, variable == nil)
	show("zero uintptr", number, number == nil)
	show("through a parameter", parameter, parameter == nil)
	show("[3]rec", records, records == nil)
	show("[4]uintptr", words, words == nil)
	show("[4]*int", pointers, pointers == nil)
	show("[2]string", strs, strs == nil)
	show("[2][3]int32", nested, nested == nil)
	show("language nil", language, language == nil)

	fmt.Println("equal to the language's nil:", literal == language, variable == language, number == language)
	fmt.Println("len:", len(literal), len(records), len(words), len(pointers), len(strs), len(nested), len(nested[0]))
}
