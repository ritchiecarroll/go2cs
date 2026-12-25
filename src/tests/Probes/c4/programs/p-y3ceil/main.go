package main

import "fmt"

func try(n string, f func()) { defer func() { fmt.Println(n, recover()) }(); f() }

func main() {
	n := 2147483592
	try("len", func() { s := make([]byte, n); _ = s })
	try("cap", func() { s := make([]byte, 0, n); _ = s })
	try("struct{}", func() { s := make([]struct{}, n); fmt.Println(len(s)) })
}
