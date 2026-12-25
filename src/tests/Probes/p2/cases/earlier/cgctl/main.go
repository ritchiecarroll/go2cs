package main

import (
	"fmt"

	"example.com/m/lib/inner"
	"example.com/m/sub"
)

func main() { fmt.Println(sub.F(), inner.G()) }
