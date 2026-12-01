package main

import "fmt"

func main() {
	for _, n := range []int{0, 42, -42, 255} {
		fmt.Printf("%d|%5d|%-5d|%05d|%+d|%x|%X|%#x|%o|%#o|%O|%b|%c|%q|%U|%#U\n", n, n, n, n, n, n, n, n, n, n, n, n, n, n, n, n)
	}
	var u8 uint8 = 200
	var i8 int8 = -100
	fmt.Printf("%x %x %b %d %v\n", u8, i8, i8, u8, i8)
	fmt.Printf("%x %X % x %#x\n", "hi", []byte{1, 171}, []byte{1, 2}, "z")
	fmt.Printf("%08.3f|%x|%X|%e\n", 3.14159, 1.5, 255.0, 0.0)
	fmt.Printf("%t %v %5t\n", true, false, true)
	fmt.Printf("%*d|%-*d|%.*f\n", 5, 1, 4, 2, 2, 3.14159)
}
