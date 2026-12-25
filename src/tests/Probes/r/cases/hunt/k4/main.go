package main

import (
	"fmt"

	template "example.com/k4/html"
)

func main() {
	t := (&template.Template{}).Funcs(template.GoFuncs)
	fmt.Println(t.Len(), len(template.FuncMap{"x": 1}))
}
