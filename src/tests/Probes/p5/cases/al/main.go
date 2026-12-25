package main

import (
	"fmt"

	"go2cs/app/in"
)

var any6 in.In6_addr

func ntoa(a in.In_addr) string { return fmt.Sprint(a.S_addr) }

func main() {
	any6.Union.A[1] = 7
	h := in.Holder{Addr: any6, V4: in.In_addr{S_addr: 9}}
	fmt.Println(h.Addr.Union.A, ntoa(h.V4), ntoa(*in.New(3)))
	fmt.Printf("%T %v\n", any6, any6 == h.Addr)
	p := (*in.In_addr)(in.New(5))
	fmt.Println(p.S_addr)
}
