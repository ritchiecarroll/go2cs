package main

import (
	"fmt"

	"fy0/lib"
)

var _ lib.All

type Namer interface { Who() string }
type Both interface { Who() string; Tag(n int) string }
type Shower interface { String() string }


func callNamer(i Namer) string { return i.Who() + " " }
func callBoth(i Both) string { return i.Who() + " " + i.Tag(1) + " " }
func callShower(i Shower) string { return i.String() + " " }

func mk() lib.P1[int] { return lib.P1[int]{ID: "O1", L0: lib.L0{ID: "E2"}, Stringer: lib.All{"F3"}} }

func fpShower() string { x := mk(); return callShower(&x) } //pShower
func fplShower() string { x := mk(); return lib.CallShower(&x) } //plShower

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("pShower", fpShower)
	try("plShower", fplShower)
}
