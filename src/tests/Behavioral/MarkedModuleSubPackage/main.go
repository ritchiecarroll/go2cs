package main

import (
	"fmt"

	"go2cs/MarkedModuleSubPackage/lib"
)

func main() {
	c := lib.New("hits")
	c.Add(2)
	c.Add(3)
	fmt.Println(c.Name, c.Count)
}
