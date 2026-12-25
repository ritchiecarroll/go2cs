package main

import (
	"fmt"

	"cref/r01named"
	"cref/r02func"
	"cref/r03first"
	"cref/r04tuple"
	"cref/r05bytes"
	"cref/r06atomicword"
	"cref/r07offset"
	"cref/r08array"
	"cref/r09iface"
	"cref/r10held"
	"cref/r11generic"
	"cref/r12genericok"
	"cref/r13namedload"
	"cref/r14nil"
	"cref/r15structcast"
	"cref/r16doubleptr"
	"cref/r17compare"
)

func try(n string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	try("r01named", r01named.Run)
	try("r02func", r02func.Run)
	try("r03first", r03first.Run)
	try("r04tuple", r04tuple.Run)
	try("r05bytes", r05bytes.Run)
	try("r06atomicword", r06atomicword.Run)
	try("r07offset", r07offset.Run)
	try("r08array", r08array.Run)
	try("r09iface", r09iface.Run)
	try("r10held", r10held.Run)
	try("r11generic", r11generic.Run)
	try("r12genericok", r12genericok.Run)
	try("r13namedload", r13namedload.Run)
	try("r14nil", r14nil.Run)
	try("r15structcast", r15structcast.Run)
	try("r16doubleptr", r16doubleptr.Run)
	try("r17compare", r17compare.Run)
}
