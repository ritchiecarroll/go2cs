package main

import "fmt"

type Name string
type Names []Name

var pkg Names

type S struct{ f Names }

func main() {
	pkg = append(pkg, "c")
	fmt.Println(pkg)
}
