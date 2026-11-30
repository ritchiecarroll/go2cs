package base

import "fmt"

// Second is ready first.
var Second = Trace("base.Second", 10)

// Third depends on nothing.
var Third = Trace("base.Third", 30)

func init() { fmt.Println("init base b.go") }
