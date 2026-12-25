package main

import (
	"fmt"
	"go/token"
	"html/template"

	"example/tfork/htmltemplate"
)

func real() template.FuncMap { return template.FuncMap{"a": 1} }

func main() {
	m := htmltemplate.Merge(htmltemplate.FuncMap{"b": 2}, htmltemplate.FuncMap(real()))
	fmt.Println(len(m), token.ADD)
}
