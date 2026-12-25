package main

import (
	"fmt"
	"testing"
)

type s struct{ testing.TB }

func (s *s) Name() string { return "s" }

type d struct {
	s
	n int
}

func use(t testing.TB) string { return t.Name() }
func main()                   { fmt.Println(use(&d{})) }
