// Go keeps the receiver of a method value, and of a deferred or spawned call, as it is at that statement. Here each lies past an
// embedded field that its package does not export, so no C# of another package can name it.
package main

import (
	"fmt"

	"BoundPastHiddenEmbed/chained"
	"BoundPastHiddenEmbed/closers"
	"BoundPastHiddenEmbed/counted"
	"BoundPastHiddenEmbed/deeper"
	"BoundPastHiddenEmbed/flushed"
	"BoundPastHiddenEmbed/positions"
	"BoundPastHiddenEmbed/written"
)

func main() {
	fmt.Println("positions")
	positions.Run()
	fmt.Println("counted")
	counted.Run()
	fmt.Println("deeper")
	deeper.Run()
	fmt.Println("closers")
	closers.Run()
	fmt.Println("written")
	written.Run()
	fmt.Println("flushed")
	flushed.Run()
	fmt.Println("chained")
	chained.Run()
}
