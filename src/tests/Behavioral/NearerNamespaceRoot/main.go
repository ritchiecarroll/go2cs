// Go names a package by its whole import path. In C# a dotted name is looked up from the namespace it is written in
// outward, so a package below a directory that has the name another path starts with finds that directory first.
package main

import (
	"fmt"

	"NearerNamespaceRoot/sigs/NearerNamespaceRoot/typed"
)

func main() {
	gateways := typed.NewGateways()
	one, name := gateways.Get()
	list, listName := gateways.List()

	fmt.Println(one.N, name, len(list.Items), list.Items[0].N, listName)
	fmt.Println(typed.Version())
	fmt.Println(typed.Second())
	fmt.Println(typed.Handled())
}
