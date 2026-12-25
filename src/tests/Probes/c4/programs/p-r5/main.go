package main

import (
	"fmt"
	"r5/lib2"
	"r5/lib3"
)

type T0 struct{ X int }
type T5 struct{ lib3.Mid }
type T8 struct{ T5 }
type T14 struct {
	*T0
	*T8
}

func main() { t := T14{&T0{}, &T8{}}; fmt.Println(lib2.Show(t), lib2.Show(&t)) }
