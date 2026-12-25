package main

import (
	"example.com/va/types"
	"fmt"
)

type Conn = types.FileInfo
type A struct {
	*Conn
	types.FileInfo
}
type B struct {
	fmt.Stringer
	*Conn
	A
}

func main() { println(A{}.Conn == nil, B{}.Conn == nil) }
