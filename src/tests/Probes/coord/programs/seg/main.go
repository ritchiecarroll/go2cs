package main

import (
	"fmt"

	"example.com/seg/error/only"
	"example.com/seg/registry/storage"
	"example.com/seg/side"
)

func main() {
	storage.Run()
	fmt.Println(side.Has(only.V{}))
}
