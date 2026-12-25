package main

import (
	"fmt"
	"testing"
)

type s struct{ testing.TB }

func (s) Name() string { return "s" }

type h interface {
	Name() string
	Helper()
}

func main() { var v h = s{}; fmt.Println(v.Name()); _, ok := any(&s{}).(testing.TB); fmt.Println(ok) }
