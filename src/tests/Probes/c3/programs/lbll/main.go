package main

import (
	"fmt"
	"lbll/lib"
)

type a struct{ *lib.Labeled }
type b struct{ *lib.Named }

func main() { fmt.Println(a{&lib.Labeled{}}.Stmt == nil, b{&lib.Named{}}.Stmt2 == nil) }
