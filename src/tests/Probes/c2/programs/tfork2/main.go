package main

import (
	"fmt"
	real "html/template"

	template "example/tfork2/fork/htmltemplate"
)

func main() {
	fmt.Println(template.Count(template.FuncMap{"a": 1}, real.FuncMap{"b": 2}))
}
