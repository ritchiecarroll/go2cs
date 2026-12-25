package main

import (
	"fmt"
	"testing"
)

type s struct{ testing.TB }

func use(t testing.TB) string { return t.Name() }

type o struct{ testing.TB }

func (o) Name() string { return "o" }
func main()            { fmt.Println(use(s{o{}}), use(o{})) }
