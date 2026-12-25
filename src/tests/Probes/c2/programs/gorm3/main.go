package main

import "fmt"

type Pool interface {
	Query(string) string
	Close() string
}

type conn struct{}

func (conn) Query(s string) string { return "rows of " + s }
func (conn) Close() string         { return "closed" }

type statement struct{ Pool }

func (s *statement) Close() string { return "own" }

func Order(s *statement) {
	type entry struct{ *statement }
	fmt.Println(entry{s}.Query("a"), entry{s}.Close())
}

func main() { Order(&statement{conn{}}) }
