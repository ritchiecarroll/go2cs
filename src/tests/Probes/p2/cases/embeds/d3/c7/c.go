// Package c7: a type assertion to the deep interface where its field is hidden.
package c7

import "example.com/probe/base"

type wrap struct{ base.Pair }

type S struct {
	wrap
	Pair string
}

func Run() string {
	var v any = S{wrap{base.Impl{"a"}}, "text"}
	p, ok := v.(base.Pair)
	if !ok {
		return "not a pair"
	}
	return p.First()
}
