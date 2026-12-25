package template

import (
	"go/token"
	htmltemplate "html/template"

	"example/tfork2/fork/template"
)

type FuncMap = template.FuncMap

func Count(a FuncMap, b htmltemplate.FuncMap) (int, string) {
	c := FuncMap{}
	for k, v := range a {
		c[k] = v
	}
	for k, v := range b {
		c[k] = v
	}
	return len(c), token.ADD.String()
}
