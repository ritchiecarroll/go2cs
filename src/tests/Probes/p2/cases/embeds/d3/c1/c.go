// Package c1: the struct declares a method, everything else is from two levels below, in a package it does not import.
package c1

import "example.com/probe/lib"

type S struct{ lib.Box }

type T struct{ lib.Box }

func (*T) First() string { return "own first" }

type C struct {
	lib.Conn
	n int
}

func (c *C) Name() string { return "own name" }

func Run() string {
	s := S{lib.NewBox("s")}
	t := &T{lib.NewBox("t")}
	c := &C{lib.NewConn(), 1}
	return s.Box.First() + t.First() + c.Name() + c.Conn.Name()
}
