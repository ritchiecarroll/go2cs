package main

import (
	"fmt"

	"go2cs/app/nin"
)

var any6 nin.In6_addr

func ntoa(a nin.In_addr) string { return fmt.Sprint(a.S_addr) }

func main() {
	any6.Union.A[1] = 7
	h := nin.Holder{Addr: any6, V4: nin.In_addr{S_addr: 9}}
	fmt.Println(h.Addr.Union.A, ntoa(h.V4), ntoa(*nin.New(3)))
	fmt.Printf("%T %v\n", any6, any6 == h.Addr)
	p := (*nin.In_addr)(nin.New(5))
	fmt.Println(p.S_addr)
}
