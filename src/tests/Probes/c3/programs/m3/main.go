package main

import "fmt"

type T struct{ s any }

func f(a any) string { return fmt.Sprint(a) }

func r(i int) any { return "abcdef"[i:] }

func main() {
	var a any = "abc"[1:]
	fmt.Println(a)
	t := T{"abc"[1:]}
	fmt.Println(t)
	fmt.Println(f("abc"[2:]), r(3))
	m := map[string]any{"a": "abc"[1:]}
	fmt.Println(m)
	fmt.Printf("%s|%*s\n", "    "[:2], 3, "ab"[1:])
	c := make(chan any, 1)
	c <- "abc"[1:]
	fmt.Println(<-c)
	panic("abc"[1:])
}
