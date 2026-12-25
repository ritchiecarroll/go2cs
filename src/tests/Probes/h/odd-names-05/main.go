package main

import "fmt"

type string []byte

func main() {
	s := string("abc")
	s[0] = 'x'
	fmt.Println(len(s), s[0], []byte(s))
}
