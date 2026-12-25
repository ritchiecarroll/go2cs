package main

import (
	"errors"
	"example.com/a1/cache"
	"fmt"
)

func main() {
	var d cache.Driver = cache.D{errors.New("x")}
	fmt.Println(d.Error(), d.Storage())
}
