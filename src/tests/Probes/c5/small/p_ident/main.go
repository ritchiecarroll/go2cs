package main

import "fmt"
import "unsafe"

func main() {
	a := [4]int{1, 2}
	s := a[:]
	p, q := (*[4]int)(s), (*[4]int)(s)
	fmt.Println(p == q, p == &a, unsafe.Pointer(&a) == unsafe.Pointer(&a[0]))
	m := map[*[4]int]int{p: 1}
	fmt.Println(m[q])
}
