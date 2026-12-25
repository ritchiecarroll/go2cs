// form a: a wider interface below a defined type, the narrow one asked through a pointer
package main

import (
	"fmt"

	"P52F/lib"
)

type w struct{ *lib.NamedBig }

func main() {
	nb := lib.NamedBig(lib.HoldsBig{Big: lib.Door{N: "d"}})
	v := w{&nb}
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
}
