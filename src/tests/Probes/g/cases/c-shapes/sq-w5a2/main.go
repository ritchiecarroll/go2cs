package main

import (
	"fmt"
	"unsafe"

	"repro/w5a2/stdio"
)

// sqlite-cs W5a: modernc.org/libc libc_windows.go keys a map by the address of each element of a package-level array of
// another package's alias of an alias of an anonymous struct (`X_iob [stdio.X_IOB_ENTRIES]stdio.FILE`). go2cs takes the
// element address with `ᏑX_iob.at<stdio.FILE>(i)`, a type argument naming a member stdio_package does not have (CS0426).
var X_iob [stdio.X_IOB_ENTRIES]stdio.FILE

var iobMap = map[uintptr]int32{}

func init() {
	for i := range X_iob {
		iobMap[uintptr(unsafe.Pointer(&X_iob[i]))] = int32(i)
	}
}

func main() {
	X_iob[1].F_cnt = 7
	fmt.Println(len(iobMap), iobMap[uintptr(unsafe.Pointer(&X_iob[2]))], X_iob[1].F_cnt)
}
