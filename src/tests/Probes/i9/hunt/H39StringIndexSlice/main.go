package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "héllo, 世界"
	fmt.Println(len(s), s[1], s[2], s[1:3], s[1:2])
	fmt.Printf("%q %q\n", s[1:2], s[8:10])
	fmt.Println(strings.Index(s, "世"), strings.IndexRune(s, '界'), strings.IndexByte(s, 'l'))
	a, b := "a\xff", "a\x80"
	fmt.Println(a > b, a < "b", "\xff" > "ÿ")
	n := "x\x00y"
	fmt.Println(len(n), n == "x\x00y", strings.Contains(n, "\x00"))
	bs := []byte(s)
	bs[0] = 'H'
	fmt.Println(s[:1], string(bs[:1]))
	t := s
	t += "!"
	fmt.Println(s, t)
	fmt.Println(strings.ToUpper("a\xffé"), strings.Repeat("ab", 3))
}
