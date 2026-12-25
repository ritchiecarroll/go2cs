package main

import "fmt"

type string []byte

func main() { s := string{65, 66}; fmt.Println(len(s), s[1]) }
