package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "a\xffb\xe2\x82c\xed\xa0\x80d\xf0\x9f\x98\x80"
	rs := []rune(s)
	fmt.Println(len(s), len(rs), utf8.RuneCountInString(s), utf8.ValidString(s))
	for _, r := range rs {
		fmt.Printf("%U ", r)
	}
	fmt.Println()
	for i, r := range s {
		fmt.Printf("%d:%U ", i, r)
	}
	fmt.Println()
	back := string(rs)
	fmt.Printf("%q %d\n", back, len(back))
	bs := []byte(s)
	fmt.Println(len(bs), bs[1])
	fmt.Println(string(bs[1:2]) == "\xff")
}
