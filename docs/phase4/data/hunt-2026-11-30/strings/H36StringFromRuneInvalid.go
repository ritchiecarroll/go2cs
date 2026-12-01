package main

import "fmt"

func main() {
	for _, r := range []rune{65, 0xE9, 0x4E16, 0x1F600, -1, 0xD800, 0xDFFF, 0x10FFFF, 0x110000, 0x7FFFFFFF} {
		s := string(r)
		fmt.Printf("%d %q %x %d\n", r, s, s, len(s))
	}
	var b byte = 0xFF
	fmt.Printf("%q\n", string(rune(b)))
	var i64 int64 = 0x41
	fmt.Println(string(rune(i64)))
}
