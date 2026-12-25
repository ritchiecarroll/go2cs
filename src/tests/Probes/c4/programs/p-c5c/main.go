package main

import "fmt"

func addrIn(xs ...int) {
	f := func() *[]int { return &xs }
	*f() = append(xs, 4)
	xs = append(xs, 5)
	fmt.Println(xs, len(*f()))
}

func plain(xs ...int) {
	p := &xs
	*p = append(*p, 9)
	fmt.Println(xs, len(*p))
}
func inOnly(xs ...int) {
	func() { p := &xs; *p = append(*p, 3) }()
	fmt.Println(xs)
}

func main() {
	addrIn(1)
	plain(1)
	inOnly(1)
}
