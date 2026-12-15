package main

import "fmt"

// A DEFINED type over a Go pointer (`type intptr *int`) converts to a defined type over unsafe.Pointer just as
// *int does, since Go converts through the operand's underlying pointer type (P3's #3 seat read, NOTE1).
type intptr *int

type intptrptr *intptr

type cellptr *cell

func namedPtrArm() {
	n := 7
	p := stringptr(intptr(&n))
	fmt.Println("named ptr", *(*int)(p))

	var ip intptr = &n
	q := stringptr(ip)
	*(*int)(q) = 11
	fmt.Println("named var write", n, *ip)

	pp := stringptr(intptrptr(&ip))
	fmt.Println("named ptr to ptr", **(*intptr)(pp))

	c := cell{n: 9}
	r := stringptr(cellptr(&c))
	churn()
	fmt.Println("named struct ptr after churn", (*cell)(r).n)

	var nilp intptr
	fmt.Println("named nil", stringptr(nilp) == nil)

	fmt.Println("named same address", uintptr(stringptr(ip)) == uintptr(stringptr(&n)))
}
