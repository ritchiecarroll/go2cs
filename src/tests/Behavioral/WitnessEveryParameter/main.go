// Method constraints whose type parameter once had no witness: a pointer that its constraint mentions, a generic type's own
// pointer parameter in a library, another package's generic type at a func type, and a constraint over another type parameter.
package main

import (
	"fmt"

	"WitnessEveryParameter/across"
	"WitnessEveryParameter/funcs"
	"WitnessEveryParameter/hidden"
	"WitnessEveryParameter/holders"
	"WitnessEveryParameter/itself"
	"WitnessEveryParameter/keys"
	"WitnessEveryParameter/library"
	"WitnessEveryParameter/words"
)

func main() {
	fmt.Println("itself")
	itself.Run()
	fmt.Println("across")
	across.Run()
	fmt.Println("library")
	library.Run()
	fmt.Println("funcs")
	funcs.Run()
	fmt.Println("hidden")
	hidden.Run()
	fmt.Println("holders")
	holders.Run()
	fmt.Println("keys")
	keys.Run()
	fmt.Println("words")
	words.Run()
}
