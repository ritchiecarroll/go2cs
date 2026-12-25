// Two deep fields of one name, of two interfaces.
package main

import (
	"fmt"
	"m8/lib"
	"m8/other"
)

type wrap struct{ lib.Namer }
type owrap struct{ other.Namer }
type S struct {
	wrap
	owrap
}

func main() {
	s := S{wrap{lib.N{S: "t"}}, owrap{other.N{}}}
	fmt.Println("01", s.Name(), s.Title())
	var n lib.Namer = s
	var o other.Namer = s
	fmt.Println("02", n.Name(), o.Title())
	_, ok1 := any(s).(lib.Namer)
	_, ok2 := any(s).(other.Namer)
	fmt.Println("03", ok1, ok2)
}
