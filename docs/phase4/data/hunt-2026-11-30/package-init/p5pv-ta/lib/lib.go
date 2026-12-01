package lib

import "fmt"

var name string

func init() {
	name = "lib-ready"
	fmt.Println("lib: init")
}

func Name() string { return name }
