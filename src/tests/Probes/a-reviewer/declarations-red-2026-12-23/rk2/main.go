// Structs that embed another package's type whose struct has an embedded interface; no method is called on them.
package main

import (
	"fmt"

	"rk2/lib2"
)

type K1 struct{ lib2.Open }
type K2 struct{ lib2.Open2 }
type K3 struct{ lib2.Wrap }
type K4 struct{ *lib2.Open }
type K5 struct{ lib2.Shown }

func main() {
	o := lib2.NewOpen("k4")
	k1, k2, k3, k4, k5 := K1{lib2.NewOpen("k1")}, K2{lib2.NewOpen2("k2")}, K3{lib2.NewWrap("k3")}, K4{&o}, K5{lib2.NewShown("k5")}
	fmt.Printf("%T %T %T %T %T\n", k1, k2, k3, k4, k5)
}
