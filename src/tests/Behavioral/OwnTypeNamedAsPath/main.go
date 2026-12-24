package main

import (
	"fmt"

	"OwnTypeNamedAsPath/crypto/compress/box"
	"OwnTypeNamedAsPath/registry/storage"
)

func main() {
	r := storage.New(4)
	fmt.Println(r.Repository("a").Describe())
	fmt.Println(r.Hold().Sum())

	p := r.Page(7)
	p.Rename("renamed")
	fmt.Println(p.Last(), p.Name())
	fmt.Println(box.New().Describe())
}
