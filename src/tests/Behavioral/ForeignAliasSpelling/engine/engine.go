// Package engine has gin's shape: methods over html/template's own type and over its alias of text/template's.
package engine

import "ForeignAliasSpelling/html/template"

type Engine struct {
	templ *template.Template
	funcs template.FuncMap
}

func (e *Engine) SetTemplate(t *template.Template) { e.templ = t }

func (e *Engine) SetFuncMap(m template.FuncMap) {
	e.funcs = m
	if e.templ != nil {
		e.templ.Funcs = m
	}
}

func (e *Engine) Render(name, arg string) string { return e.templ.Render(name, arg) }

func (e *Engine) Len() int { return len(e.funcs) }
