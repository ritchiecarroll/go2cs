package main

import (
	"fmt"
	"testing"

	"example.com/probe/lib"
)

type own struct{ lib.All }

func (*own) private() {}

type stub struct{ testing.TB }

func isTB(v any) bool { _, ok := v.(testing.TB); return ok }

func main() {
	fmt.Println("T", isTB(&testing.T{}), "B", isTB(&testing.B{}), "F", isTB(&testing.F{}), "M", isTB(&testing.M{}))
	a := &lib.All{N: "all"}
	fmt.Println(isTB(a), isTB(&own{*a}), isTB(&lib.Own{All: *a}), isTB(*a))
	s := stub{&testing.T{}}
	fmt.Println(isTB(s), isTB(&s), isTB(struct{ testing.TB }{s}))
}
