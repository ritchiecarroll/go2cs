package main

import (
	"fmt"
	"strings"
)

func main() {
	var s string
	for _, r := range []rune{'a', 'é', 0x1F600, 0xD800} {
		s += string(r)
	}
	fmt.Printf("%q %d\n", s, len(s))
	var sb strings.Builder
	sb.WriteByte(0xff)
	sb.WriteRune(-5)
	sb.WriteString("ok")
	fmt.Printf("%q %d\n", sb.String(), sb.Len())
	b := []byte("abc")
	str := string(b)
	b[0] = 'X'
	fmt.Println(str, string(b))
	rs := []rune("héllo")
	rs[1] = 'e'
	fmt.Println(string(rs))
	fmt.Println(strings.Map(func(r rune) rune { return r + 1 }, "abc\xff"))
}
