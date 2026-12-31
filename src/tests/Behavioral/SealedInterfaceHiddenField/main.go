// An interface of another package with an unexported method, met by a method that lies past a field its package does not export, or
// that a generic type declares over its own parameters.
package main

import (
	"fmt"

	"SealedInterfaceHiddenField/generic"
	"SealedInterfaceHiddenField/held"
	"SealedInterfaceHiddenField/places"
	"SealedInterfaceHiddenField/proxied"
)

func main() {
	fmt.Println("held")
	held.Run()
	fmt.Println("generic")
	generic.Run()
	fmt.Println("proxied")
	proxied.Run()
	fmt.Println("places")
	places.Run()
}
