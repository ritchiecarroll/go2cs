package main

import (
	"fmt"

	_ "go2cs/probe/b"
	_ "go2cs/probe/c"
	"go2cs/probe/reg"
)

func main() { fmt.Println(reg.Order) }
