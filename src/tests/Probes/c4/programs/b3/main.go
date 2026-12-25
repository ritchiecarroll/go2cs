package main

import (
	"example.com/b3/types/types/cache"
	"fmt"
)

func main() {
	var d cache.Driver = cache.D{}
	fmt.Println(d.Error(), d.Storage())
}
