package main

import (
	"fmt"
	"testing"
)

type s struct{ testing.TB }
type p struct{ *testing.T }
type wide interface {
	testing.TB
	Name() string
}
type run interface {
	testing.TB
	Run(string, func(*testing.T)) bool
}
type own struct{}

func (own) private() {}

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	list := []struct {
		name string
		v    any
	}{
		{"B", &testing.B{}}, {"T", &testing.T{}}, {"F", &testing.F{}}, {"s", s{}}, {"&s", &s{}},
		{"p", p{}}, {"&p", &p{}}, {"own", own{}}, {"T value", testing.T{}},
	}
	for _, e := range list {
		try(e.name+" TB", func() { _ = e.v.(testing.TB) })
		try(e.name+" wide", func() { _ = e.v.(wide) })
		try(e.name+" run", func() { _ = e.v.(run) })
		switch e.v.(type) {
		case run:
			fmt.Println("  run")
		case testing.TB:
			fmt.Println("  TB")
		default:
			fmt.Println("  none")
		}
	}
}
