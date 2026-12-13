package main

import (
	"fmt"

	"MainGoLibraryName/compiler"
)

// compiler is a library package that keeps some of its code in a file named main.go (as
// gnostic-models' compiler package does). Only a `package main` main.go marks a command.
func main() {
	ctx := compiler.NewContext("root", nil)
	child := compiler.NewContext("items", ctx)
	fmt.Println(child.Description())
	fmt.Println(compiler.Version, compiler.Kind(ctx))
}
