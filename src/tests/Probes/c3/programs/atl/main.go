package main

import (
	"fmt"

	"ariga.io/atlas/schemahcl"
)

func main() {
	var v struct {
		Name string `spec:"name"`
	}
	err := schemahcl.New().EvalBytes([]byte("name = \"x\"\n"), &v, nil)
	fmt.Println(v.Name, err)
}
