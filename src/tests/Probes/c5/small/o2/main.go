package main

import (
	"fmt"
	"unsafe"
)

type call struct{ fn unsafe.Pointer }

func (c *call) run(p unsafe.Pointer) int { return (*(*func(unsafe.Pointer) int)(unsafe.Pointer(&c)))(p) }

func double(p unsafe.Pointer) int { return *(*int)(p) * 2 }

func main() {
	f := double
	c := *(**call)(unsafe.Pointer(&f))
	x := 21
	fmt.Println(c.run(unsafe.Pointer(&x)))
}
