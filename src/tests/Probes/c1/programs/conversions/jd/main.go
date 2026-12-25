package main

import (
	"fmt"
	"unsafe"
)

type S []int

func main() {
	s := S{1, 2}
	fmt.Println(*unsafe.SliceData(s))
}
