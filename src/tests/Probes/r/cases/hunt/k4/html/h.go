// Package template is the html one.
package template

import (
	"go/token"
	htmltemplate "html/template"

	template "example.com/k4/text"
	"example.com/k4/types"
)

type FuncMap = template.FuncMap

var funcMap = template.FuncMap{"a": 1}

var GoFuncs = funcMap

var Safe types.HTML = types.HTML(htmltemplate.HTMLEscapeString("x"))

type Template struct {
	text *template.Template
	pos  token.Pos
}

func (t *Template) Funcs(funcMap FuncMap) *Template {
	t.text = &template.Template{Funcs: funcMap}
	return t
}

func (t *Template) Len() int { return len(t.text.Funcs) }
