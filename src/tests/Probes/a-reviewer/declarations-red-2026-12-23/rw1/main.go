// Structs where a method of an embedded interface hides a deeper field of the same name.
package main

import (
	"fmt"

	"rw1/lib"
)

type Namer interface{ Name() string }

type nm string

func (n nm) Name() string { return string(n) }

type W1 struct {
	lib.Y1
	Namer
}

type W2 struct {
	lib.Y2
	Namer
}

type W3 struct {
	lib.Y3
	Namer
}

type W4 struct {
	lib.Y4
	Namer
}

type W5 struct {
	lib.Y5
	Namer
}

type W6 struct {
	lib.Y6
	Namer
	Stringer string
}

func main() {
	w1, w2, w3, w4, w5, w6 := W1{Namer: nm("m1")}, W2{Namer: nm("m2")}, W3{Namer: nm("m3")}, W4{Namer: nm("m4")}, W5{Namer: nm("m5")}, W6{Namer: nm("m6")}
	w1.Y1.Name, w2.Y2.Name, w3.Y3.Name, w4.Y4.Name, w5.Y5.Name = "f1", "f2", "f3", "f4", "f5"
	fmt.Println("01", w1.Name(), w1.Y1.Name)
	fmt.Println("02", w2.Name(), w2.Y2.Name)
	fmt.Println("03", w3.Name(), w3.Y3.Name)
	fmt.Println("04", w4.Name(), w4.Y4.Name)
	fmt.Println("05", w5.Name(), w5.Y5.Name)
	fmt.Println("06", w6.Name(), w6.Stringer == "")
}
