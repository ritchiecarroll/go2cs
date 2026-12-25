package main

import (
	"fmt"
	"unsafe"
)

type box struct{ n int }

func word(i interface{}) *byte {
	type eface struct {
		_    uintptr
		data unsafe.Pointer
	}
	return (*byte)((*eface)(unsafe.Pointer(&i)).data)
}

func main() {
	a, b := &box{1}, &box{2}
	fmt.Println(word(a) == word(a), word(a) == word(b))
}
