// Package template is the target of html/template's alias, under the same package name.
package template

type FuncMap map[string]func(string) string

type Template struct{ Text string }
