// Structs that embed another package's type whose struct has an embedded interface; and call the promoted method.
package main

import (
	"fmt"

	"rk3/lib2"
)

type K2 struct{ lib2.Open2 }
type K3 struct{ lib2.Wrap }
type K5 struct{ lib2.Shown }

func main() {
	k2, k3, k5 := K2{lib2.NewOpen2("k2")}, K3{lib2.NewWrap("k3")}, K5{lib2.NewShown("k5")}
	fmt.Printf("%T %T %T\n", k2, k3, k5)
	fmt.Println(k2.Error(), k3.Error(), k5.Error())
	var e error = k3
	fmt.Println(e)
}
