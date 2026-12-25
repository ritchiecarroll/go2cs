package main

import (
	"fmt"

	"example.com/p4/cased"
	"example.com/p4/parser"
	"example.com/p4/plain"
)

func main() { fmt.Println(plain.Run(), cased.Run(), parser.Run()) }
