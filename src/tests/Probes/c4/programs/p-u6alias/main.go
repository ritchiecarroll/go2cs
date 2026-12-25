package main

import (
	"fmt"
	"u6alias/lib"
)

type DF lib.FA
type DST lib.STA

func main() { fmt.Println(DF(func(int) bool { return true })(1), DST{3}) }
