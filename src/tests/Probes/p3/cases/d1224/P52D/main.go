// form b: an interface of main's over lib's, asked through a pointer
package main

import (
	"fmt"

	"P52D/lib"
)

type onlyGate interface{ lib.Gate }
type extra struct{}

func (extra) Extra() string { return "extra" }

type w struct {
	*lib.Holds
	extra
}

func useOnly(g onlyGate) string { return lib.Use(g) }

func main() {
	h := lib.Holds{Gate: lib.Door{N: "d"}}
	v := w{&h, extra{}}
	fmt.Println(useOnly(v), "|", useOnly(&v), "|", lib.Use(v), "|", lib.Use(&v))
}
