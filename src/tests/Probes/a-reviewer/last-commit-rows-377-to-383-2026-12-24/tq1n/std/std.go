// Package template is the second owner of the names FuncMap and Node.
package template

import "tq1/std/inner"

type FuncMap = inner.Funcs

type Node = inner.Leaf

func Size(f FuncMap) int { return len(f) }

func Leaf(n int) Node { return Node{N: n} }
