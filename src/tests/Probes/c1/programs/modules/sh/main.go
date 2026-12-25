package main

import (
	"os"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func main() {
	f, err := syntax.NewParser().Parse(strings.NewReader("if   true;then echo   $((1+2)) \"a$b\" ; fi\n"), "")
	if err != nil {
		panic(err)
	}
	syntax.NewPrinter().Print(os.Stdout, f)
}
