package main

import (
	"fmt"

	"kk3/uv"
)

type Mod uintptr
type Ptr uintptr
type Num int64
type Unt uint

func main() {
	f := 10.5
	m, d := uv.Mod(f), uv.Dog(f)
	fmt.Println(Mod(m), Ptr(m), Num(m), Unt(m))
	fmt.Println(Mod(d), Ptr(d), Num(d), Unt(d))
	fmt.Println(uintptr(m), uintptr(d), uintptr(f), Ptr(f))
	fmt.Println(uint64(Mod(d)), uint64(uintptr(d)))
}
