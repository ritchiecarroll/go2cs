package main

import (
	"fmt"

	"P3PN1/cmd/tool/inner/deep"
	"P3PN1/cmd/tool/internal/x"
	"P3PN1/cmd/tool/pub"
)

func main() { fmt.Println(x.Double(21), pub.Name(), deep.Level()) }
