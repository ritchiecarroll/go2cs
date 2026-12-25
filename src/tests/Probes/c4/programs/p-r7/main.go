package main

import (
	"fmt"
	"r7/lib2"
	"r7/lib3"
)

type T0 struct{ X int }
type T5 struct {
	*lib2.Gen[int]
	lib3.Mid
}
type T8 struct{ T5 }
type T14 struct {
	*T0
	lib2.Str
	*T8
}

func main() {
	t := T14{&T0{}, "", &T8{T5{Gen: &lib2.Gen[int]{}}}}
	fmt.Println(lib2.Show(t), lib2.Show(&t))
}
