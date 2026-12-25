package main

import "fmt"

func put(s string, v any) { fmt.Println(s, v) }

func main() {
	i := 1
	x := "abc"[i:]
	var y string
	y = "abc"[:i]
	x, y = "abc"[i:], "abc"[:i]
	func(s string) { fmt.Println(s) }("abc"[i:])
	switch "\xffb"[0:] {
	case "\xffb":
		fmt.Println(x, y)
	}
	put("abc"[i:], x)
}
