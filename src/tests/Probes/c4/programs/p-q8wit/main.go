package main

import (
	"fmt"
	"q8wit/lib"
)

type named interface{ Name() string }

func F[T named](x T) string  { var z T; _ = z; return x.Name() }
func G[T named](xs []T) (s string) { for _, x := range xs { s += x.Name() }; return }

func main() { fmt.Println(F(lib.V{}), F(&lib.V{}), G([]lib.V{{}, {}}), G([]*lib.V{{}})) }
