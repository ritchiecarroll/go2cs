package template

type FuncMap map[string]any

type Template struct{ F FuncMap }

func (t *Template) Funcs(m FuncMap) *Template { t.F = m; return t }
