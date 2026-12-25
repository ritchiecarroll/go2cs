package main

import "fmt"

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	s := []int{1, 2, 3}
	i, j := 5, 1
	try("index", func() { _ = s[i] })
	try("slice hi", func() { _ = s[:i] })
	try("slice inverted", func() { _ = s[2:j] })
	var nilS []int
	try("nil index", func() { _ = nilS[0] })
	str := "abc"
	try("string index", func() { _ = str[i] })
	try("string slice", func() { _ = str[i:] })
	arr := [3]int{}
	try("array index", func() { _ = arr[i] })
	try("neg", func() { k := -1; _ = s[k] })
	var e interface{ M() }
	try("nil iface method", func() { e.M() })
	var a any = "x"
	try("bad assert", func() { _ = a.(int) })
	try("bad assert iface", func() { _ = a.(fmt.Stringer) })
	try("make neg", func() { n := -1; _ = make([]int, n) })
}
