package main

import (
	"fmt"
	"r6/lib2"
	"r6/lib3"
)

type T0 struct{ lib2.Str }
type T3 struct{ T0 }
type T5 struct {
	*lib2.Gen[int]
	lib3.Mid
}
type T8 struct{ T5 }
type T14 struct {
	*T3
	lib2.Str
	*T8
}

func main() {
	t := T14{&T3{}, "", &T8{T5{Gen: &lib2.Gen[int]{}}}}
	fmt.Println(lib2.Show(t), lib2.Show(&t))
}
