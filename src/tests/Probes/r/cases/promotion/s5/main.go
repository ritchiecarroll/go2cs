package main

import (
	"fmt"

	"s5/lib"
	"s5/lib2"
)

func main() {
	t := lib.Twice{A2: &lib2.A2{A1: &lib2.A1{}}}
	fmt.Println("Twice", lib2.IsSealed(t), lib2.IsSealed(&t), lib2.Seal(t), lib2.Seal(&t))
	u := lib.TwiceV{}
	fmt.Println("TwiceV", lib2.IsSealed(u), lib2.IsSealed(&u), lib2.Seal(u), lib2.Seal(&u))
	o := lib.One{}
	fmt.Println("One", lib2.IsSealed(o), lib2.IsSealed(&o), lib2.Seal(o), lib2.Seal(&o))
	l := lib.Local{}
	fmt.Println("Local", lib2.IsSealed(l), lib2.IsSealed(&l), lib2.Seal(l), lib2.Seal(&l))
}
