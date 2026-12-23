package main

import (
	"fmt"

	"OwnTypeNamedAsPath/registry/storage"
)

func main() {
	r := storage.New(4)
	fmt.Println(r.Repository("a").Describe())
	fmt.Println(r.Hold().Sum())
	fmt.Println(r.Page(7).Last())
}
