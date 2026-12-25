package main

import (
	"fmt"
	"unsafe"

	"repro/w5a/stdio"
)

// sqlite-cs W5a (S12's shape as a generic type argument): modernc.org/libc libc_windows.go keys a map by the address
// of each element of a package-level array of another package's alias (`X_iob [3]stdio.FILE`). go2cs takes the element
// address with `ᏑX_iob.at<stdio.FILE>(i)`, and `stdio.FILE` there named a member stdio_package does not have (CS0426).
var X_iob [3]stdio.FILE

func main() {
	iobMap := map[uintptr]int32{}

	for i := range len(X_iob) {
		iobMap[uintptr(unsafe.Pointer(&X_iob[i]))] = int32(i)
	}

	fmt.Println(len(iobMap), iobMap[uintptr(unsafe.Pointer(&X_iob[2]))])
}
