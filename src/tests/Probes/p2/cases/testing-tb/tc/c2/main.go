package main

import (
	"fmt"
	"testing"
)

type s struct {
	testing.TB
	logs []string
}

func (s *s) Helper()                   {}
func (s *s) Name() string              { return "s" }
func (s *s) Errorf(f string, a ...any) { s.logs = append(s.logs, fmt.Sprintf(f, a...)) }
func use(t testing.TB) string          { t.Errorf("x"); return t.Name() }
func main()                            { x := &s{}; fmt.Println(use(x), x.logs) }
