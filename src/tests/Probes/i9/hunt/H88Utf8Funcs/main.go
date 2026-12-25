package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	r, n := utf8.DecodeRuneInString("\xff")
	fmt.Println(r, n, r == utf8.RuneError)
	r, n = utf8.DecodeRuneInString("")
	fmt.Println(r, n)
	r, n = utf8.DecodeLastRuneInString("a\xe2\x82")
	fmt.Println(r, n)
	buf := make([]byte, 4)
	fmt.Println(utf8.EncodeRune(buf, 0xD800), buf)
	fmt.Println(utf8.RuneLen(-1), utf8.RuneLen(0x10FFFF), utf8.ValidRune(0xD800))
	fmt.Println(utf8.AppendRune(nil, 0x1F600), utf8.FullRuneInString("\xe2\x82"))
	var nb []byte
	fmt.Printf("%q %d\n", string(nb), len(string(nb)))
	arr := [3]byte{'a', 'b', 'c'}
	fmt.Println(string(arr[:]), string(arr[1:2]))
}
