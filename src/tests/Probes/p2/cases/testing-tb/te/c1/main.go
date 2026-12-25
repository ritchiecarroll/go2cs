package main

import (
	"fmt"
	"testing"

	"example.com/probe/lib"
)

type plain struct{ testing.TB }
type over plain
type named struct{ testing.TB }

func (named) Name() string { return "named" }

func use(t testing.TB) string { return fmt.Sprintf("%T", t) }

func main() {
	fmt.Println("T", lib.IsTB(&testing.T{}), lib.Kind(&testing.T{}))
	fmt.Println("B", lib.IsTB(&testing.B{}), lib.Kind(&testing.B{}))
	fmt.Println("F", lib.IsTB(&testing.F{}), lib.Kind(&testing.F{}))
	fmt.Println("M", lib.IsTB(&testing.M{}), lib.IsTB(testing.T{}))
	t := &testing.T{}
	fmt.Println("plain", lib.IsTB(plain{t}), lib.IsTB(&plain{t}), lib.IsTB(over{t}), lib.IsTB(&over{t}))
	fmt.Println("named", lib.IsTB(named{t}), lib.IsTB(&named{t}), lib.IsTB(lib.Named{TB: t}), lib.IsTB(&lib.Named{TB: t}))
	fmt.Println(use(t), use(&testing.B{}))
	var x testing.TB = &testing.B{}
	_, b := x.(*testing.B)
	fmt.Println(b, lib.IsTB(x))
}
