package main

import (
	"fmt"
	"strconv"
)

func main() {
	s := "h\xffi\x00é\U0001F600"
	fmt.Printf("%v|%s|%q|%+q|%x|% x|%X\n", s, s, s, s, s, s, s)
	fmt.Println(strconv.Quote(s), strconv.QuoteToASCII(s))
	b := []byte(s)
	fmt.Printf("%v|%s|%q|%x\n", b, b, b, b)
	fmt.Printf("%c %c %q %U\n", 0x41, 0x1F600, 'x', 0xE9)
	fmt.Printf("%q %q\n", rune(-1), rune(0x110000))
	fmt.Printf("%5.2s|%-5s|%05d\n", "abc", "x", 42)
}
