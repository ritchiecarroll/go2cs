package main

import (
	"fmt"
	"r8/lib2"
	"r8/lib3"
)

type T0 struct{ X int }
type T5 struct {
	*lib2.Gen[int]
	lib3.Mid
}
type T14 struct {
	*T0
	*T5
}

func main() { t := T14{&T0{}, &T5{Gen: &lib2.Gen[int]{}}}; fmt.Println(lib2.Show(t), lib2.Show(&t)) }
