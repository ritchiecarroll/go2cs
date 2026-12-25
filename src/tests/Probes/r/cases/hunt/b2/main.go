package main

import (
	"fmt"

	template "example.com/b2/internal/go_templates/htmltemplate"
)

func main() {
	fmt.Println(new(template.Template).Funcs(template.GoFuncs).Len())
}
