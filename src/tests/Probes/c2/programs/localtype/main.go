package main

import "fmt"

type Pool interface{ Query(string) string }

type conn struct{}

func (conn) Query(s string) string { return "rows of " + s }

type statement struct{ Pool }

func Order(s *statement) {
	type entry struct{ *statement }
	fmt.Println(entry{s}.Query("a"))
}

func main() { Order(&statement{conn{}}) }
