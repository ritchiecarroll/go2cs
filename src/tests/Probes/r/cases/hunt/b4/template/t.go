// Package template wraps text/template.
package template

import "text/template"

type FuncMap = template.FuncMap

func Defaults() FuncMap { return FuncMap{"up": func(s string) string { return s + "!" }} }
