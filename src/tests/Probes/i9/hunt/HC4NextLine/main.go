package main

import "fmt"

func main() {
	s := "a\u0085b"
	fmt.Printf("%q %d\n", s, len(s))
}
