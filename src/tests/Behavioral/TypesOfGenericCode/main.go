// Types and values that generic code makes of a []<-chan int or a []Any (type Any interface{}). Go knows which type each is. The
// converted program knows the C# type alone there, which is that of a []chan int or a []any too, so such a type meets both.
package main

import (
	"fmt"

	"TypesOfGenericCode/caches"
	"TypesOfGenericCode/equal"
	"TypesOfGenericCode/exact"
	"TypesOfGenericCode/registered"
	"TypesOfGenericCode/relatives"
	"TypesOfGenericCode/tables"
	"TypesOfGenericCode/values"
)

func main() {
	fmt.Println("equal")
	equal.Run()
	fmt.Println("relatives")
	relatives.Run()
	fmt.Println("values")
	values.Run()
	fmt.Println("exact")
	exact.Run()
	fmt.Println("tables")
	tables.Run()
	fmt.Println("registered")
	registered.Run()
	fmt.Println("caches")
	caches.Run()
}
