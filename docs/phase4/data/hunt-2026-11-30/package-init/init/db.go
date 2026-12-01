package main

import (
	"fmt"

	_ "go2cs/probe/driver"
	"go2cs/probe/registry"
)

var conn = registry.Open("d")

func main() {
	fmt.Println(conn, label)
}
