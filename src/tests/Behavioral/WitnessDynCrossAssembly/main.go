package main

import (
	"fmt"

	"WitnessDynCrossAssembly/elem"
	"WitnessDynCrossAssembly/made"
	"WitnessDynCrossAssembly/typed"
	"WitnessDynCrossAssembly/user"
)

func main() {
	fmt.Println(typed.Run())
	fmt.Println(user.Run())
	fmt.Println(user.Fill())

	// Both packages name one Go type for a value type argument of a third package.
	var shelf *made.Shelf[elem.Val]
	var labels []string
	shelf, labels = made.Make()
	shelf.Add(elem.Val{N: "main"})
	fmt.Println(shelf.Labels(), labels)
	_, same := any(*shelf).(made.Shelf[elem.Val])
	fmt.Println(same)
}
