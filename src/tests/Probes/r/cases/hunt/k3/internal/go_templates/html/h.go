// Package template is the html one.
package template

import (
	"go/token"

	template "example.com/k3/internal/go_templates/text"
	"example.com/k3/types"
)

type FuncMap = template.FuncMap

var funcMap = template.FuncMap{"a": 1}

var GoFuncs = funcMap

var Safe types.HTML = "x"

type Template struct {
	text *template.Template
	pos  token.Pos
}

func (t *Template) Funcs(funcMap FuncMap) *Template {
	t.text = &template.Template{Funcs: funcMap}
	return t
}

func (t *Template) Len() int { return len(t.text.Funcs) }
