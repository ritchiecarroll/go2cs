// Package lib embeds interfaces through aliases: of an unnamed interface, of its own interface, of another package's.
package lib

import "al1/api"

type Anon = interface {
	N() int
	m() int
}

type Named interface {
	N() int
	m() int
}

type Own = Named

type Figure = api.Shape

type impl struct{ n int }

func (i impl) N() int { return i.n }
func (i impl) m() int { return 10 * i.n }

type X1 struct{ Anon }
type X2 struct{ Own }
type X3 struct{ Figure }
type X4 struct{ Named }

func New1(n int) X1 { return X1{impl{n}} }
func New2(n int) X2 { return X2{impl{n}} }
func New3(n int) X3 { return X3{api.Square{Side: n}} }
func New4(n int) X4 { return X4{impl{n}} }

func CallAnon(a Anon) int   { return a.m() + a.N() }
func CallNamed(a Named) int { return a.m() - a.N() }
