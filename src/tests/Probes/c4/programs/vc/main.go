package main

import "example.com/vc/types"

type Conn = types.FileInfo
type B struct {
	*Conn
	types.FileInfo
}

func (B) Name() string { return "b" }

func main() { println(B{}.Conn == nil) }
