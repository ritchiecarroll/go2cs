package main

import "example.com/vb/types"

type B struct{ types.FileInfo }

func (B) Name() string { return "b" }

func main() { println(B{}.N) }
