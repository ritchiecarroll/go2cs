package main

import (
	"fmt"

	first "SameNamedPackageAliases/a/util"
	"SameNamedPackageAliases/aliased"
	second "SameNamedPackageAliases/b/util"
	third "SameNamedPackageAliases/c/util"
	"SameNamedPackageAliases/dots"
	"SameNamedPackageAliases/dotted"
	"SameNamedPackageAliases/flags"
	"SameNamedPackageAliases/indirect"
	"SameNamedPackageAliases/tags"
)

func main() {
	b := flags.Bools(3)
	k1 := b.First(first.Kind(5))
	k2 := b.Second(second.Kind(5))
	m1, m2 := b.Mix(first.Kind(10), second.Kind(10))
	fmt.Printf("%v %T\n", k1, k1)
	fmt.Printf("%v %T\n", k2, k2)
	fmt.Printf("%v %T %v %T\n", m1, m1, m2, m2)
	k3, m3 := b.Third(first.Kind(7), third.Mode(2))
	fmt.Printf("%v %T %v %T\n", k3, k3, m3, m3)
	k4, zero := tags.Tagger{}.With(first.Kind(4))
	fmt.Printf("%v %T %v\n", k4, k4, zero)
	fmt.Println(tags.Count(), tags.Third())
	used, err := aliased.User{}.Use(second.Kind(6))
	fmt.Println(aliased.Count(), used, err)
	fmt.Println(dotted.NewTaker(3).Take(second.Kind(1)), dotted.Picker{}.Pick(first.Kind(9)))
	fmt.Println(indirect.First(), indirect.Second())
	fmt.Println(dots.First{}.Take(first.Kind(2)), dots.Second{}.Take(second.Kind(2)))
}
