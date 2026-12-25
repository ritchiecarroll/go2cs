package main

import (
	"fmt"
	"testing"

	"example.com/probe/lib"
)

type own struct {
	testing.TB
	n int
}

type named struct{}

func (named) Name() string { return "named" }

type both struct {
	named
	own
}

type below struct{ lib.Wrap }
type ptr struct{ *own }

type less interface {
	Name() string
	Helper()
}

func use(t testing.TB) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "stopped"
		}
	}()
	return t.Name()
}

func main() {
	o := own{n: 1}
	fmt.Println(use(o), use(&o), use(ptr{&o}), use(below{}), use(both{}), use(&both{}))
	fmt.Println(lib.Ask(o), lib.Ask(&o), lib.Ask(below{}), lib.Ask(lib.Wrap{}), lib.Ask(3))
	var l less = o
	fmt.Println(l != nil)
}
