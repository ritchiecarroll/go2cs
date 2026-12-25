package main

import (
	"fmt"
	"u5wk/lib"
)

type D interface{ Decode() string }
type E struct{ lib.Chain }

func main() { c := lib.New(); fmt.Println(c.Decode(), D(c).Decode(), E{c}.Decode()) }
