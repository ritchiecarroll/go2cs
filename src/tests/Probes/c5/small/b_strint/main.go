package main

import "fmt"

func main() { i := int64(0x110000); fmt.Printf("%q %q\n", string(rune(65)), string(rune(i))) }
