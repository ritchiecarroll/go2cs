// Another package's struct embeds the predeclared error: the field cannot be named from here, its method is promoted.
package main

import (
	"errors"
	"fmt"
	"m8/lib"
)

type S struct{ lib.B }
type SP struct{ *lib.B }
type SW struct{ lib.Wide }
type deepS struct{ S }

func main() {
	s := S{lib.NewB("one")}
	fmt.Println("01", s.Error())
	var e error = s
	fmt.Println("02", e.Error(), e)
	_, ok := any(s).(error)
	fmt.Println("03", ok)
	b := lib.NewB("two")
	sp := SP{&b}
	fmt.Println("04", sp.Error())
	e = sp
	fmt.Println("05", e)
	var target lib.E
	fmt.Println("06", errors.As(e, &target), target.M)
	w := SW{lib.NewWide("three")}
	fmt.Println("07", w.Name(), w.Error())
	var n lib.Namer = w
	e = w
	fmt.Println("08", n.Name(), e.Error())
	d := deepS{s}
	e = d
	fmt.Println("09", d.Error(), e.Error())
	fmt.Printf("10 %v %s\n", s, sp)
}
