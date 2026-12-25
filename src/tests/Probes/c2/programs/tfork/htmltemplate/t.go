package htmltemplate

import "text/template"

type FuncMap = template.FuncMap

func Merge(a, b FuncMap) FuncMap {
	for k, v := range b {
		a[k] = v
	}
	return a
}
