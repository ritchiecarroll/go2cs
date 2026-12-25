// FuncWordShapes, the two stores alone: w2 writes a func into a word slot, w1 writes a word into a func variable.
package main

import (
	"fmt"
	"unsafe"
)

func add(a, b int) int { return a + b }

func main() {
	var slot uintptr
	*(*func(int, int) int)(unsafe.Pointer(&slot)) = add
	fmt.Println("w2 slot nonzero:", slot != 0)

	var z func(int, int) int = add
	*(*uintptr)(unsafe.Pointer(&z)) = 0
	fmt.Println("w1 zero is nil:", z == nil)
}
