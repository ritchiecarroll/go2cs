// A nil pointer to an array, converted from a nil unsafe.Pointer or from the number 0, keeps the
// array's length in its type, as the language's own nil (*[N]T)(nil) does.
//
// Every form in show() reaches the array door, which is handed N, and reads Go's length. The forms
// in pinned() are an unnamed array whose element is an array or holds a reference: their length is
// not carried (docs/KnownIssues.md, "Reflection refuses the length of an unnamed array type built
// without a value"), so this row prints only what both sides agree on, and the golden pins how they
// are converted. When the converter starts handing them N, the golden moves.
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

func pinned(np unsafe.Pointer) {
	pointers := (*[4]*int)(np)
	strs := (*[2]string)(np)
	nested := (*[2][3]int32)(np)
	fmt.Println("pinned: nil", pointers == nil, strs == nil, nested == nil)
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
	language := (*[4]byte)(nil)

	show("unsafe.Pointer(nil)", literal, literal == nil)
	show("nil variable", variable, variable == nil)
	show("zero uintptr", number, number == nil)
	show("through a parameter", parameter, parameter == nil)
	show("[3]rec", records, records == nil)
	show("[4]uintptr", words, words == nil)
	show("language nil", language, language == nil)

	fmt.Println("equal to the language's nil:", literal == language, variable == language, number == language)
	fmt.Println("len:", len(literal), len(records), len(words))

	pinned(np)
}
