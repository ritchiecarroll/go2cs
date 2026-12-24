package main

import (
	"fmt"
	"unsafe"
)

// `*(*string)(unsafe.Pointer(&b))` over a []byte, where the pointer reaches the conversion in a variable, a parameter or a field:
// a json encoder hands its functions the address of a buffer and reads it as a string.

type raw []byte

type record struct {
	name string
	b    []byte
	r    raw
}

type encoder struct {
	at unsafe.Pointer
}

func (e encoder) text() string { return *(*string)(e.at) }

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func text(p unsafe.Pointer) string { return *(*string)(p) }

func quote(p unsafe.Pointer) string {
	s := *(*string)(p)
	out := []byte{'"'}

	for i := range len(s) {
		out = append(out, s[i])
	}

	return string(append(out, '"'))
}

func main() {
	b := []byte("hello")
	r := raw("defined")
	x := &record{"n", []byte("field"), raw("defined field")}

	p := unsafe.Pointer(&b)
	fmt.Println(*(*string)(unsafe.Pointer(&b)), *(*string)(p), text(p), quote(p), encoder{p}.text())
	fmt.Println(text(noescape(unsafe.Pointer(&b))))
	fmt.Println(text(unsafe.Pointer(&r)), text(unsafe.Pointer(&x.b)), text(unsafe.Pointer(&x.r)))

	w := b[1:3]
	fmt.Println(text(unsafe.Pointer(&w)), len(text(unsafe.Pointer(&w))))

	all := [][]byte{b, w, []byte("last")}
	fmt.Println(text(unsafe.Pointer(&all[0])), text(unsafe.Pointer(&all[2])))

	// The string shares the slice's bytes.
	s := text(p)
	b[0] = 'J'
	fmt.Println(s, text(p))

	// The pointer follows the variable.
	b = append(b, " there"...)
	fmt.Println(text(p), len(text(p)))

	var none []byte
	fmt.Println(text(unsafe.Pointer(&none)) == "", quote(unsafe.Pointer(&none)))
}
