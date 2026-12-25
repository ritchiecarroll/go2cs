package main

import (
	"fmt"

	"example.com/x3/elem"
	"example.com/x3/lib"
)

func main() {
	fmt.Println(lib.Ord2[*elem.Node]{V: &elem.Node{K: 1}}.Below(&elem.Node{K: 0}), lib.Ord2[*elem.Node]{V: &elem.Node{K: 1}}.Below(&elem.Node{K: 4}))
	fmt.Println(lib.Ord[*elem.Node]{V: &elem.Node{K: 1}}.Below(&elem.Node{K: 0}), lib.Ord[*elem.Node]{V: &elem.Node{K: 1}}.Below(&elem.Node{K: 4}))
}
