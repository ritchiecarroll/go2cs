package main

import (
	"fmt"

	"example.com/probe/registry/storage"
)

func main() {
	r := storage.New(4)
	fmt.Println(r.Repository("a").Describe())
	fmt.Println(r.Hold().Sum())
}
