package main

import (
	"fmt"
	"u5hid/lib"
)

func main() { c := lib.New(); fmt.Println(c.Decode()) }
