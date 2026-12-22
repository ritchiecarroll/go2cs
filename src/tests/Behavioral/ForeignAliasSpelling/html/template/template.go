// Package template has the name of the package its alias FuncMap reaches, as html/template has text/template's.
package template

import "ForeignAliasSpelling/text/template"

type FuncMap = template.FuncMap

type Template struct {
	HTML  string
	Funcs FuncMap
}

func (t *Template) Render(name, arg string) string {
	if f, ok := t.Funcs[name]; ok {
		return "<" + t.HTML + ">" + f(arg)
	}
	return "<" + t.HTML + ">" + arg
}
