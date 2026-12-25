package main

import (
	"example.com/b1/types/cache"
	"fmt"
)

func main() {
	var d cache.Driver = cache.D{}
	fmt.Println(d.Error(), d.Storage())
}
