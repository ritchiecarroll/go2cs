// Review probe: a local alias of an array of the type parameter.
package main

import "fmt"

func typed[V any]() any { type row = [2]V; var r row; return r }

func main() {
	fmt.Println(typed[[3]int](), typed[int]())
}
