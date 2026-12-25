package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func toBytes(s string) (b []byte) {
	sh := (*reflect.StringHeader)(unsafe.Pointer(&s))
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	bh.Data = sh.Data
	bh.Len = sh.Len
	bh.Cap = sh.Len
	return b
}

func main() { fmt.Println(toBytes("hey"), string(toBytes("x"))) }
