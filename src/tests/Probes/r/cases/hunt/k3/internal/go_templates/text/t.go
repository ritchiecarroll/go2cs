// Package template is the text one.
package template

type FuncMap map[string]any

type Template struct{ Funcs FuncMap }
