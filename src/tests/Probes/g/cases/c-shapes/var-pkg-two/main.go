package main

import ("fmt"; "unsafe")

var ux, uy struct{ A uint32 }

func main() {
	ux.A, uy.A = 1, 2
	fmt.Println(*(*uint32)(unsafe.Pointer(&ux)) + uy.A)
}
