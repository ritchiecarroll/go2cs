package main

import (
	"fmt"

	first "SameNamedPackageAliases/a/util"
	second "SameNamedPackageAliases/b/util"
	"SameNamedPackageAliases/flags"
)

func main() {
	b := flags.Bools(3)
	k1 := b.First(first.Kind(5))
	k2 := b.Second(second.Kind(5))
	fmt.Printf("%v %T\n", k1, k1)
	fmt.Printf("%v %T\n", k2, k2)
}
