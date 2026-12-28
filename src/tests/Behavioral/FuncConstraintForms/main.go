// Type parameters whose constraint names a func type beside methods, beside other types, or over an unnamed struct, and a call whose
// several values fill variables of such a type.
package main

import (
	"fmt"

	"FuncConstraintForms/across"
	"FuncConstraintForms/inplace"
	"FuncConstraintForms/methods"
	"FuncConstraintForms/nils"
	"FuncConstraintForms/several"
	"FuncConstraintForms/unions"
	"FuncConstraintForms/unnamed"
)

func main() {
	fmt.Println("methods")
	methods.Run()
	fmt.Println("nils")
	nils.Run()
	fmt.Println("unions")
	unions.Run()
	fmt.Println("unnamed")
	unnamed.Run()
	fmt.Println("several")
	several.Run()
	fmt.Println("across")
	across.Run()
	fmt.Println("in place")
	inplace.Run()
}
