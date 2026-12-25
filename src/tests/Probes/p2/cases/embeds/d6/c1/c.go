// Package c1: a local struct whose other embed supplies half
package c1

import "example.com/probe/ctx"

type two interface {
	First() string
	Second() string
}

type impl struct{}

func (impl) First() string  { return "first" }
func (impl) Second() string { return "second" }

type wrap struct{ two }

type half struct{}

func (half) First() string { return "half first" }

func Run() string {
	type outer struct {
		wrap
		half
	}
	o := outer{wrap: wrap{impl{}}}
	x := struct {
		*wrap
		half
		ctx.Named
	}{wrap: &o.wrap, Named: "n"}
	return o.wrap.First() + o.half.First() + x.wrap.Second()
}

func Near() string {
	type outer struct {
		two
		First int
	}
	o := outer{impl{}, 1}
	return o.two.Second()
}
