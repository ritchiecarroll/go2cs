// Package c6: the struct's other embed supplies some methods, at the interface's own depth or above it.
package c6

import (
	"io"

	"example.com/probe/base"
)

type wrap struct{ base.Pair }

type half struct{}

func (half) First() string { return "half first" }

type deepHalf struct{ half }

type above struct {
	wrap
	half
}

type same struct {
	wrap
	deepHalf
}

type closer struct{ io.Closer }

type both struct {
	closer
	rc
}

type rc struct{ io.ReadCloser }

func Run() string {
	a := above{wrap: wrap{base.Impl{"a"}}}
	s := same{wrap: wrap{base.Impl{"s"}}}
	b := both{}
	_ = b
	return a.First() + s.wrap.First() + s.deepHalf.First()
}
