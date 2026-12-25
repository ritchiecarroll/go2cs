package template

import (
	htmltemplate "html/template"
	"go/token"

	template "example.com/b2/internal/go_templates/texttemplate"
)

type FuncMap = template.FuncMap

type CSS = htmltemplate.CSS

type Template struct{ text *template.Template }

var funcMap = template.FuncMap{"a": 1}

var GoFuncs = funcMap

func (t *Template) Funcs(funcMap FuncMap) *Template {
	t.text = (&template.Template{}).Funcs(template.FuncMap(funcMap))
	return t
}

func (t *Template) Len() int { return len(t.text.F) + int(token.NoPos) }
