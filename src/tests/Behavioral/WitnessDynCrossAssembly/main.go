package main

import (
	"fmt"

	"WitnessDynCrossAssembly/typed"
	"WitnessDynCrossAssembly/user"
)

func main() {
	fmt.Println(typed.Run())
	fmt.Println(user.Run())
	fmt.Println(user.Fill())
}
