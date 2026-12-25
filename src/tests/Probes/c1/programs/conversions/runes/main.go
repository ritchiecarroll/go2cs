package main

import (
	"fmt"
	"unsafe"
)

type chars struct {
	slice []byte
	runes bool
}

func of(r []rune) chars { return chars{slice: *(*[]byte)(unsafe.Pointer(&r)), runes: true} }

func (c *chars) get() []rune { return *(*[]rune)(unsafe.Pointer(&c.slice)) }

func main() {
	c := of([]rune("aé世"))
	fmt.Println(len(c.slice), string(c.get()))
}
