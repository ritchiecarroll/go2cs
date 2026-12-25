// A type named like its package that overrides every method of the interface it embeds.
package main

import (
	"fmt"

	"ps5/parts"
	"ps5/store"
)

func main() {
	for i, l := range store.Run() {
		fmt.Println("store", i+1, l)
	}
	fmt.Println("second package:", parts.Ask(store.New("n")), store.New("o").Get("k"))
}
