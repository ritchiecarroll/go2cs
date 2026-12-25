package main

import (
	"fmt"
	"testing"
)

type s struct{ testing.TB }
type n struct{}

func (n) Name() string { return "n" }

type d struct {
	n
	e
}
type e struct{ testing.TB }

func use(t testing.TB) string { return t.Name() }
func main()                   { fmt.Println(use(d{}), use(&d{}), use(s{d{}})) }
