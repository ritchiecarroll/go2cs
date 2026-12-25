package main

import (
	"example.com/c1/error/cache"
	"fmt"
)

func main() {
	c := cache.Ctx{}
	fmt.Println(c.Close())
	fmt.Println(c.Read(nil))
}
