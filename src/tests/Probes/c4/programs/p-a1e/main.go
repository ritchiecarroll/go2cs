package main

import "fmt"

func ask(v any) bool { _, ok := v.(interface{ Name() string }); return ok }

type n1 string

func (n n1) Name() string { return string(n) }

func MkIfaces() []interface{ Name() string } { return []interface{ Name() string }{n1("a")} }

func main() { fmt.Println(ask(n1("a")), len(MkIfaces())) }
